package operator

import (
	operatorsv1alpha1 "github.com/operator-framework/api/pkg/operators/v1alpha1"
	"k8s.io/apimachinery/pkg/util/validation"
)

const (
	// namespaceSuffixLen is the length of the random suffix appended to namespaces to avoid collisions
	namespaceSuffixLen = 5
	// targetSuffix is appended to the install namespace to form the target namespace
	targetSuffix = "-target"
	// maxAppNameLen keeps the target namespace within the K8s DNS label limit
	maxAppNameLen = validation.DNS1035LabelMaxLength - namespaceSuffixLen - len("-") - len(targetSuffix)

	// maxNamespaceSuffixLen keeps room for at least one character of the app
	// name, the joining hyphen, and the target suffix within the K8s DNS
	// label limit.
	maxNamespaceSuffixLen = validation.DNS1123LabelMaxLength - len("-") - len(targetSuffix) - 1

	// secretName is the K8s secret name which stores the auth keys for the private registry access
	secretName = "registry-auth-keys"

	// pipelineServiceAccount is the name of the service account which is used by the pipeline
	pipelineServiceAccount = "pipeline"

	// registryViewerRole is the name of the ClusterRole which is used by SA to view the image registry
	registryViewerRole = "registry-viewer"

	// imagePullerRole is the name of the ClusterRole which is used by SA to pull images from the image registry
	imagePullerRole = "system:image-puller"

	// openshiftMarketplaceNamespace is the project name for the default openshift marketplace
	openshiftMarketplaceNamespace = "openshift-marketplace"

	// errorPrefix is the prefix used by goroutines to send error messages on the same channel as the data
	errorPrefix = "error:"

	// imageRegistryService is the service name of the image registry
	imageRegistryService = "image-registry.openshift-image-registry.svc"

	// certDocumentationURL operator policy documentation url
	certDocumentationURL = "https://access.redhat.com/documentation/en-us/red_hat_software_certification/latest/html-single/red_hat_openshift_software_certification_policy_guide/index#con-operator-requirements_openshift-sw-cert-policy-products-managed"
)

var (
	approvedRegistries = map[string]struct{}{
		"registry.connect.dev.redhat.com":   {},
		"registry.connect.qa.redhat.com":    {},
		"registry.connect.stage.redhat.com": {},
		"registry.connect.redhat.com":       {},
		"registry.redhat.io":                {},
		"registry.access.redhat.com":        {},
	}

	prioritizedInstallModes = []operatorsv1alpha1.InstallModeType{
		operatorsv1alpha1.InstallModeTypeOwnNamespace,
		operatorsv1alpha1.InstallModeTypeSingleNamespace,
		operatorsv1alpha1.InstallModeTypeMultiNamespace,
		operatorsv1alpha1.InstallModeTypeAllNamespaces,
	}
)
