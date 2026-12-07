package operator

import (
	"context"
	"errors"
	"os"
	"strings"
	"time"

	fakecranev1 "github.com/google/go-containerregistry/pkg/v1/fake"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	operatorsv1alpha1 "github.com/operator-framework/api/pkg/operators/v1alpha1"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	apiruntime "k8s.io/apimachinery/pkg/runtime"
	fakecg "k8s.io/client-go/kubernetes/fake"
	crclient "sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	"github.com/redhat-openshift-ecosystem/openshift-preflight/artifacts"
	"github.com/redhat-openshift-ecosystem/openshift-preflight/internal/image"
	"github.com/redhat-openshift-ecosystem/openshift-preflight/internal/openshift"
	test "github.com/redhat-openshift-ecosystem/openshift-preflight/internal/test"
)

var _ = Describe("DeployableByOLMCheck", func() {
	var (
		deployableByOLMCheck DeployableByOlmCheck
		imageRef             image.ImageReference
		testcontext          context.Context
		clientBuilder        *fake.ClientBuilder
	)

	BeforeEach(func() {
		fakeImage := fakecranev1.FakeImage{}
		imageRef.ImageInfo = &fakeImage
		imageRef.ImageFSPath = "./testdata/all_namespaces"

		now := metav1.Now()
		og.Status.LastUpdated = &now
		deployableByOLMCheck = *NewDeployableByOlmCheck("test_indeximage", "", "", WithCSVTimeout(1*time.Second), WithSubscriptionTimeout(1*time.Second))
		deployableByOLMCheck.namespaceSuffix = func(int) string { return "abcde" }
		scheme := apiruntime.NewScheme()
		Expect(openshift.AddSchemes(scheme)).To(Succeed())
		Expect(appsv1.AddToScheme(scheme)).To(Succeed())
		clientBuilder = fake.NewClientBuilder().
			WithScheme(scheme).
			WithObjects(&csvDefault, &csvMarketplace, &ns, &secret, &sub, &og, &deployment).
			WithLists(&pods, &isList)

		deployableByOLMCheck.client = clientBuilder.
			WithObjects(&csv).
			Build()

		deployableByOLMCheck.k8sClientset = fakecg.NewClientset()

		// Temp artifacts dir
		tmpDir, err := os.MkdirTemp("", "deployable-by-olm-*")
		Expect(err).ToNot(HaveOccurred())
		aw, err := artifacts.NewFilesystemWriter(artifacts.WithDirectory(tmpDir))
		Expect(err).ToNot(HaveOccurred())
		testcontext = artifacts.ContextWithWriter(context.Background(), aw)
		testcontext = test.NewTestLoggerContext(testcontext)
		DeferCleanup(os.RemoveAll, tmpDir)
	})

	Describe("When deploying an operator using OLM", func() {
		Context("When the only supported install mode is AllNamespaces", func() {
			It("Should pass Validate", func() {
				ok, err := deployableByOLMCheck.Validate(testcontext, imageRef)
				Expect(err).ToNot(HaveOccurred())
				Expect(ok).To(BeTrue())
			})
		})
		Context("When the supported install modes are OwnNamespace and SingleNamespace", func() {
			BeforeEach(func() {
				imageRef.ImageFSPath = "./testdata/own_namespace"

				// changing the namespace since OwnNamespace operators CSV get applied to `InstallNamespace`
				ownCSV := csv.DeepCopy()
				ownCSV.Namespace = "p-testPackage-abcde"

				scheme := apiruntime.NewScheme()
				Expect(openshift.AddSchemes(scheme)).To(Succeed())
				deployableByOLMCheck.client = fake.NewClientBuilder().
					WithScheme(scheme).
					WithObjects(&csvDefault, &csvMarketplace, &ns, &secret, &sub, &og, ownCSV).
					WithLists(&pods, &isList).
					Build()
			})
			It("OperatorGroup should use InstallNamespace and Should pass Validate", func() {
				ok, err := deployableByOLMCheck.Validate(testcontext, imageRef)
				Expect(err).ToNot(HaveOccurred())
				Expect(ok).To(BeTrue())
			})
		})
		Context("When the only supported install mode is SingleNamespace", func() {
			BeforeEach(func() {
				imageRef.ImageFSPath = "./testdata/single_namespace"
			})
			It("OperatorGroup should use InstallNamespace and Should pass Validate", func() {
				ok, err := deployableByOLMCheck.Validate(testcontext, imageRef)
				Expect(err).ToNot(HaveOccurred())
				Expect(ok).To(BeTrue())
			})
		})
		Context("When the only supported install mode is MultiNamespace", func() {
			BeforeEach(func() {
				imageRef.ImageFSPath = "./testdata/multi_namespace"
			})
			It("OperatorGroup should use InstallNamespace and Should pass Validate", func() {
				ok, err := deployableByOLMCheck.Validate(testcontext, imageRef)
				Expect(err).ToNot(HaveOccurred())
				Expect(ok).To(BeTrue())
			})
		})
		Context("When installedCSV field of Subscription is not set", func() {
			BeforeEach(func() {
				badSub := sub
				Expect(deployableByOLMCheck.client.Get(testcontext, crclient.ObjectKey{
					Name:      "p-testPackage",
					Namespace: "p-testPackage-abcde",
				}, &badSub)).To(Succeed())
				badSub.Status.InstalledCSV = ""
				Expect(deployableByOLMCheck.client.Update(testcontext, &badSub, &crclient.UpdateOptions{})).To(Succeed())
			})
			It("Should fail Validate", func() {
				ok, err := deployableByOLMCheck.Validate(testcontext, imageRef)
				Expect(err).To(HaveOccurred())
				Expect(ok).To(BeFalse())
			})
		})
		Context("When index image is in a custom namespace and CSV has been created successfully", func() {
			BeforeEach(func() {
				deployableByOLMCheck.indexImage = "image-registry.openshift-image-registry.svc/namespace/indeximage:v0.0.0"
			})
			It("Should pass Validate", func() {
				ok, err := deployableByOLMCheck.Validate(testcontext, imageRef)
				Expect(err).ToNot(HaveOccurred())
				Expect(ok).To(BeTrue())
			})
		})
		Context("When index image is in a private registry and CSV has been created successfully", func() {
			BeforeEach(func() {
				// dockerconfig.json is just an empty file. It just needs to exist.
				deployableByOLMCheck.dockerConfig = "./testdata/dockerconfig.json"
			})
			It("Should pass Validate", func() {
				ok, err := deployableByOLMCheck.Validate(testcontext, imageRef)
				Expect(err).ToNot(HaveOccurred())
				Expect(ok).To(BeTrue())
			})
		})
		Context("When the non-default channel is being tested", func() {
			BeforeEach(func() {
				deployableByOLMCheck.channel = "non-default-channel"
			})
			It("Should pass Validate", func() {
				ok, err := deployableByOLMCheck.Validate(testcontext, imageRef)
				Expect(err).ToNot(HaveOccurred())
				Expect(ok).To(BeTrue())
			})
		})
	})

	Describe("operatorMetadata namespace generation", func() {
		Context("When namespaceSuffix returns a non-empty value", func() {
			It("Should append the suffix to InstallNamespace and TargetNamespace", func() {
				data, err := deployableByOLMCheck.operatorMetadata(testcontext, imageRef)
				Expect(err).ToNot(HaveOccurred(), "failed to load operator metadata")
				Expect(data.InstallNamespace).To(Equal("p-testPackage-abcde"), "install namespace should include the generated suffix")
				Expect(data.TargetNamespace).To(Equal("p-testPackage-abcde-target"), "target namespace should derive from the suffixed install namespace")
			})
		})
		Context("When a custom namespace suffix is provided", func() {
			BeforeEach(func() {
				WithNamespaceSuffix("mysuf")(&deployableByOLMCheck)
			})
			It("Should use the custom suffix instead of the generated one", func() {
				data, err := deployableByOLMCheck.operatorMetadata(testcontext, imageRef)
				Expect(err).ToNot(HaveOccurred(), "failed to load operator metadata")
				Expect(data.InstallNamespace).To(Equal("p-testPackage-mysuf"), "install namespace should include the custom suffix")
				Expect(data.TargetNamespace).To(Equal("p-testPackage-mysuf-target"), "target namespace should derive from the custom suffixed install namespace")
			})
		})
		Context("When a custom namespace suffix starts with a digit", func() {
			BeforeEach(func() {
				WithNamespaceSuffix("2abcde")(&deployableByOLMCheck)
			})
			It("Should accept the suffix because the namespace starts with the app name", func() {
				data, err := deployableByOLMCheck.operatorMetadata(testcontext, imageRef)
				Expect(err).ToNot(HaveOccurred(), "a suffix that starts with a digit should be valid")
				Expect(data.InstallNamespace).To(Equal("p-testPackage-2abcde"), "install namespace should include the digit-leading suffix")
				Expect(data.TargetNamespace).To(Equal("p-testPackage-2abcde-target"), "target namespace should derive from the digit-leading suffix")
			})
		})
		Context("When a custom namespace suffix is provided and appName exceeds the maximum length", func() {
			BeforeEach(func() {
				WithNamespaceSuffix("mysuffix")(&deployableByOLMCheck)
			})
			It("Should truncate to keep namespaces within the 63-char DNS label limit", func() {
				imageRef.ImageFSPath = "./testdata/long_name"
				data, err := deployableByOLMCheck.operatorMetadata(testcontext, imageRef)
				Expect(err).ToNot(HaveOccurred(), "failed to load operator metadata for long package name")
				Expect(data.TargetNamespace).To(HaveLen(63), "target namespace should not exceed DNS label limit")
				Expect(data.InstallNamespace).To(Equal("this-is-a-very-long-package-name-that-exceeds-f-mysuffix"), "appName should be truncated to fit the custom suffix")
				Expect(data.TargetNamespace).To(Equal("this-is-a-very-long-package-name-that-exceeds-f-mysuffix-target"), "target namespace should append -target to install namespace")
			})
		})
		Context("When the custom namespace suffix is exactly the maximum length", func() {
			suffix := strings.Repeat("a", maxNamespaceSuffixLen)
			BeforeEach(func() {
				WithNamespaceSuffix(suffix)(&deployableByOLMCheck)
				imageRef.ImageFSPath = "./testdata/long_name"
			})
			It("Should keep the target namespace within the 63-char DNS label limit", func() {
				data, err := deployableByOLMCheck.operatorMetadata(testcontext, imageRef)
				Expect(err).ToNot(HaveOccurred(), "a suffix at the maximum length should be valid")
				Expect(data.InstallNamespace).To(Equal("t-"+suffix), "appName should be truncated to one character")
				Expect(data.TargetNamespace).To(HaveLen(63), "target namespace should not exceed DNS label limit")
			})
		})
		Context("When the custom namespace suffix produces an invalid namespace", func() {
			DescribeTable("Should return an error from operatorMetadata",
				func(suffix string) {
					WithNamespaceSuffix(suffix)(&deployableByOLMCheck)
					_, err := deployableByOLMCheck.operatorMetadata(testcontext, imageRef)
					Expect(err).To(HaveOccurred(), "an invalid namespace suffix should be rejected")
				},
				Entry("suffix with uppercase characters", "Abcde"),
				Entry("suffix with invalid characters", "abc_de"),
				Entry("suffix with a leading hyphen", "-abcde"),
				Entry("suffix with a trailing hyphen", "abcde-"),
				Entry("suffix that exceeds the DNS label limit", "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"),
			)
		})
		Context("When appName exceeds the maximum length", func() {
			It("Should truncate to keep namespaces within the 63-char DNS label limit", func() {
				imageRef.ImageFSPath = "./testdata/long_name"
				data, err := deployableByOLMCheck.operatorMetadata(testcontext, imageRef)
				Expect(err).ToNot(HaveOccurred(), "failed to load operator metadata for long package name")
				Expect(data.InstallNamespace).To(HaveLen(56), "install namespace should be truncated appName + suffix")
				Expect(data.TargetNamespace).To(HaveLen(63), "target namespace should not exceed DNS label limit")
				Expect(data.InstallNamespace).To(Equal("this-is-a-very-long-package-name-that-exceeds-fift-abcde"), "appName should be truncated to 50 chars before suffix")
				Expect(data.TargetNamespace).To(Equal("this-is-a-very-long-package-name-that-exceeds-fift-abcde-target"), "target namespace should append -target to install namespace")
			})
		})
	})

	Describe("namespace lifecycle", func() {
		It("Should not delete a namespace that the check did not create", func() {
			existingNS := corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: "existing-ns"}}
			scheme := apiruntime.NewScheme()
			Expect(openshift.AddSchemes(scheme)).To(Succeed())
			Expect(appsv1.AddToScheme(scheme)).To(Succeed())
			deployableByOLMCheck.client = fake.NewClientBuilder().WithScheme(scheme).WithObjects(&existingNS).Build()
			deployableByOLMCheck.initOpenShiftEngine()

			data := operatorData{
				App:              "testapp",
				Channel:          "stable",
				PackageName:      "testpkg",
				CatalogImage:     "quay.io/example/index:latest",
				InstallNamespace: "existing-ns",
				TargetNamespace:  "existing-ns-target",
				InstallModes: map[operatorsv1alpha1.InstallModeType]operatorsv1alpha1.InstallMode{
					operatorsv1alpha1.InstallModeTypeAllNamespaces: {
						Type:      operatorsv1alpha1.InstallModeTypeAllNamespaces,
						Supported: true,
					},
				},
			}

			Expect(deployableByOLMCheck.setUp(testcontext, &data)).To(Succeed())
			Expect(deployableByOLMCheck.createdNamespaces).To(ConsistOf(data.TargetNamespace), "only the created namespace should be tracked for cleanup")

			deployableByOLMCheck.cleanUp(testcontext, data)

			_, err := deployableByOLMCheck.openshiftClient.GetNamespace(testcontext, data.InstallNamespace)
			Expect(err).ToNot(HaveOccurred(), "a reused install namespace should survive cleanup")

			_, err = deployableByOLMCheck.openshiftClient.GetNamespace(testcontext, data.TargetNamespace)
			Expect(errors.Is(err, openshift.ErrNotFound)).To(BeTrue(), "a target namespace created by the check should be deleted")
		})
	})

	AssertMetaData(&deployableByOLMCheck)

	DescribeTable("Image Registry validation",
		func(bundleImages []string, expected bool) {
			ok := checkImageSource(context.Background(), bundleImages)
			Expect(ok).To(Equal(expected))
		},
		Entry("registry.connect.dev.redhat.com", []string{"registry.connect.dev.redhat.com/"}, true),
		Entry("registry.connect.qa.redhat.com", []string{"registry.connect.qa.redhat.com/"}, true),
		Entry("registry.connect.stage.redhat.com", []string{"registry.connect.stage.redhat.com/"}, true),
		Entry("registry.connect.redhat.com", []string{"registry.connect.redhat.com"}, true),
		Entry("registry.redhat.io", []string{"registry.redhat.io"}, true),
		Entry("registry.access.redhat.com", []string{"registry.access.redhat.com/ubi8/ubi"}, true),
		Entry("quay.io", []string{"quay.io/rocrisp/preflight-operator-bundle:v1"}, false),
	)
})
