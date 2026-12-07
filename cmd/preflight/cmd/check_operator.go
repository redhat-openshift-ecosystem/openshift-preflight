package cmd

import (
	"context"
	"fmt"
	"io"
	"os"

	"github.com/go-logr/logr"
	"github.com/spf13/cobra"

	"github.com/redhat-openshift-ecosystem/openshift-preflight/artifacts"
	"github.com/redhat-openshift-ecosystem/openshift-preflight/internal/cli"
	"github.com/redhat-openshift-ecosystem/openshift-preflight/internal/formatters"
	"github.com/redhat-openshift-ecosystem/openshift-preflight/internal/lib"
	"github.com/redhat-openshift-ecosystem/openshift-preflight/internal/runtime"
	"github.com/redhat-openshift-ecosystem/openshift-preflight/internal/viper"
	"github.com/redhat-openshift-ecosystem/openshift-preflight/operator"
	"github.com/redhat-openshift-ecosystem/openshift-preflight/version"
)

func checkOperatorCmd(runpreflight runPreflight) *cobra.Command {
	checkOperatorCmd := &cobra.Command{
		Use:   "operator",
		Short: "Run checks for an Operator",
		Long:  `This command will run the Certification checks for an Operator bundle image. `,
		Args:  checkOperatorPositionalArgs,
		// this fmt.Sprintf is in place to keep spacing consistent with cobras two spaces that's used in: Usage, Flags, etc
		Example: fmt.Sprintf("  %s", "preflight check operator quay.io/repo-name/operator-bundle:version"),
		RunE: func(cmd *cobra.Command, args []string) error {
			return checkOperatorRunE(cmd, args, runpreflight)
		},
	}

	viper := viper.Instance()
	checkOperatorCmd.Flags().String("namespace", "", "Deprecated: this flag is no longer used.")
	_ = viper.BindPFlag("namespace", checkOperatorCmd.Flags().Lookup("namespace"))
	_ = checkOperatorCmd.Flags().MarkDeprecated("namespace", "scorecard integration has been removed, in favor of direct bundle validation")

	checkOperatorCmd.Flags().String("serviceaccount", "", "Deprecated: this flag is no longer used.")
	_ = viper.BindPFlag("serviceaccount", checkOperatorCmd.Flags().Lookup("serviceaccount"))
	_ = checkOperatorCmd.Flags().MarkDeprecated("serviceaccount", "scorecard integration has been removed, in favor of direct bundle validation")

	checkOperatorCmd.Flags().String("scorecard-image", "", "Deprecated: scorecard integration has been removed.")
	_ = viper.BindPFlag("scorecard_image", checkOperatorCmd.Flags().Lookup("scorecard-image"))
	_ = checkOperatorCmd.Flags().MarkDeprecated("scorecard-image", "scorecard integration has been removed, in favor of direct bundle validation")

	checkOperatorCmd.Flags().String("scorecard-wait-time", "", "Deprecated: scorecard integration has been removed.")
	_ = viper.BindPFlag("scorecard_wait_time", checkOperatorCmd.Flags().Lookup("scorecard-wait-time"))
	_ = checkOperatorCmd.Flags().MarkDeprecated("scorecard-wait-time", "scorecard integration has been removed, in favor of direct bundle validation")

	checkOperatorCmd.Flags().String("channel", "", "The name of the operator channel which is used by DeployableByOLM to deploy the operator.\n"+
		"If empty, the default operator channel in bundle's annotations file is used.. (env: PFLT_CHANNEL)")
	_ = viper.BindPFlag("channel", checkOperatorCmd.Flags().Lookup("channel"))

	checkOperatorCmd.Flags().String("namespace-suffix", "", "A predefined suffix appended to the namespaces created by DeployableByOLM, allowing\n"+
		"resources to be created in the deploy namespace in advance. Use a unique suffix to\n"+
		"avoid collisions with other runs. If empty, a random suffix is generated.\n"+
		"(env: PFLT_NAMESPACE_SUFFIX)")
	_ = viper.BindPFlag("namespace_suffix", checkOperatorCmd.Flags().Lookup("namespace-suffix"))

	checkOperatorCmd.Flags().Duration("csv-timeout", 0, "The Duration of time to wait for the ClusterServiceVersion to become healthy.\n"+
		"If empty the default of 180s will be used. (env: PFLT_CSV_TIMEOUT)")
	_ = viper.BindPFlag("csv_timeout", checkOperatorCmd.Flags().Lookup("csv-timeout"))

	checkOperatorCmd.Flags().Duration("subscription-timeout", 0, "The Duration of time to wait for the Subscription to become healthy.\n"+
		"If empty the default of 180s will be used. (env: PFLT_SUBSCRIPTION_TIMEOUT)")
	_ = viper.BindPFlag("subscription_timeout", checkOperatorCmd.Flags().Lookup("subscription-timeout"))

	_ = checkOperatorCmd.Flags().MarkHidden("csv-timeout")
	_ = checkOperatorCmd.Flags().MarkHidden("subscription-timeout")

	return checkOperatorCmd
}

// ensureKubeconfigIsSet ensures that the KUBECONFIG environment variable has a value.
func ensureKubeconfigIsSet() error {
	if _, ok := os.LookupEnv("KUBECONFIG"); !ok {
		return fmt.Errorf("environment variable KUBECONFIG could not be found")
	}

	return nil
}

// ensureIndexImageConfigIsSet ensures that the PFLT_INDEXIMAGE environment variable has
// a value.
func ensureIndexImageConfigIsSet() error {
	if catalogImage := viper.Instance().GetString("indexImage"); len(catalogImage) == 0 {
		return fmt.Errorf("environment variable PFLT_INDEXIMAGE could not be found")
	}

	return nil
}

// checkOperatorRunE executes checkOperator using the user args to inform the execution.
func checkOperatorRunE(cmd *cobra.Command, args []string, runpreflight runPreflight) error {
	ctx := cmd.Context()
	logger, err := logr.FromContext(ctx)
	if err != nil {
		//coverage:ignore
		return fmt.Errorf("invalid logging configuration")
	}

	logger.Info("certification library version", "version", version.Version.String())
	operatorImage := args[0]

	// Render the Viper configuration as a runtime.Config
	cfg, err := runtime.NewConfigFrom(*viper.Instance())
	if err != nil {
		//coverage:ignore
		return fmt.Errorf("invalid configuration: %w", err)
	}

	ctx, _, err = configureArtifactsWriter(ctx, cfg.Artifacts)
	if err != nil {
		//coverage:ignore
		return err
	}

	formatter, err := formatters.NewByName(formatters.DefaultFormat)
	if err != nil {
		//coverage:ignore
		return err
	}

	opts := generateOperatorCheckOptions(cfg)

	kubeconfig, err := func() ([]byte, error) {
		kubeconfigFile, err := os.Open(cfg.Kubeconfig)
		if err != nil {
			return nil, fmt.Errorf("unable to open provided kubeconfig file: %s", err)
		}
		defer kubeconfigFile.Close()
		return io.ReadAll(kubeconfigFile)
	}()
	if err != nil {
		return fmt.Errorf("unable to read provided kubeconfig file's contents: %s", err)
	}

	checkoperator := operator.NewCheck(operatorImage, cfg.IndexImage, kubeconfig, opts...)

	cmd.SilenceUsage = true
	return runpreflight(
		ctx,
		checkoperator.Run,
		cli.CheckConfig{
			IncludeJUnitResults: cfg.WriteJUnit,
			SubmitResults:       false, // operator results are not submitted.
		},
		formatter,
		&runtime.ResultWriterFile{},
		&lib.NoopSubmitter{},
	)
}

func checkOperatorPositionalArgs(cmd *cobra.Command, args []string) error {
	if len(args) != 1 {
		return fmt.Errorf("an operator bundle image positional argument is required")
	}

	if err := ensureKubeconfigIsSet(); err != nil {
		return err
	}

	if err := ensureIndexImageConfigIsSet(); err != nil {
		return err
	}

	return nil
}

// generateOperatorCheckOptions returns options to be used with OperatorCheck based on cfg.
func generateOperatorCheckOptions(cfg *runtime.Config) []operator.Option {
	opts := []operator.Option{
		operator.WithDockerConfigJSONFromFile(cfg.DockerConfig),
	}

	if cfg.Channel != "" {
		opts = append(opts, operator.WithOperatorChannel(cfg.Channel))
	}

	if cfg.NamespaceSuffix != "" {
		opts = append(opts, operator.WithNamespaceSuffix(cfg.NamespaceSuffix))
	}

	if cfg.Insecure {
		opts = append(opts, operator.WithInsecureConnection())
	}

	if cfg.CSVTimeout != 0 {
		opts = append(opts, operator.WithCSVTimeout(cfg.CSVTimeout))
	}

	if cfg.SubscriptionTimeout != 0 {
		opts = append(opts, operator.WithSubscriptionTimeout(cfg.SubscriptionTimeout))
	}

	return opts
}

// configureArtifactsWriter adds a filesystem ArtifactsWriter to the context.
func configureArtifactsWriter(ctx context.Context, dir string) (context.Context, *artifacts.FilesystemWriter, error) {
	artifactsWriter, err := artifacts.NewFilesystemWriter(artifacts.WithDirectory(dir))
	if err != nil {
		//coverage:ignore
		return ctx, &artifacts.FilesystemWriter{}, err
	}

	return artifacts.ContextWithWriter(ctx, artifactsWriter), artifactsWriter, nil
}
