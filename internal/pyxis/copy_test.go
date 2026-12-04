package pyxis

import (
	"encoding/json"
	"time"

	. "github.com/onsi/ginkgo/v2/dsl/core"
	. "github.com/onsi/gomega"
)

var _ = Describe("CertificationInput.DeepCopy", func() {
	Context("when the input has populated fields", func() {
		var original *CertificationInput

		BeforeEach(func() {
			var testResults TestResults
			err := json.Unmarshal([]byte(`{"results":{"passed":[{"name":"check"}]}}`), &testResults)
			Expect(err).ToNot(HaveOccurred(), "test fixture JSON should unmarshal into TestResults")

			original = &CertificationInput{
				CertProject: &CertProject{
					CertificationStatus: "Started",
				},
				CertImage: &CertImage{
					Repositories: []Repository{
						{
							Registry: "registry.example.com",
							Tags: []Tag{
								{Name: "latest"},
							},
						},
					},
					ParsedData: &ParsedData{
						Labels:                 []Label{{Name: "name", Value: "original"}},
						Layers:                 []string{"original-layer"},
						UncompressedLayerSizes: []Layer{{LayerID: "original-layer", Size: 1}},
					},
					FreshnessGrades: []FreshnessGrade{{Grade: "A"}},
				},
				TestResults: &testResults,
				RpmManifest: &RPMManifest{
					RPMS: []RPM{{Name: "original-rpm"}},
				},
				Artifacts: []Artifact{{Filename: "artifact"}},
			}
		})

		It("does not share mutable fields with the input", func() {
			copied := original.DeepCopy()

			copied.CertProject.CertificationStatus = "In Progress"
			copied.CertImage.Repositories[0].Registry = "copy.example.com"
			copied.CertImage.Repositories[0].Tags[0].Name = "copy"
			copied.CertImage.ParsedData.Labels[0].Value = "copy"
			copied.CertImage.ParsedData.Layers[0] = "copy-layer"
			copied.CertImage.ParsedData.UncompressedLayerSizes[0].LayerID = "copy-layer"
			copied.CertImage.FreshnessGrades[0].Grade = "B"
			copied.TestResults.Results.Passed[0].Name = "copy-check"
			copied.RpmManifest.RPMS[0].Name = "copy-rpm"
			copied.Artifacts[0].ImageID = "copy-image"

			Expect(original.CertProject.CertificationStatus).To(Equal("Started"), "CertificationInput.DeepCopy should not copy CertProject")
			Expect(original.CertImage.Repositories[0].Registry).To(Equal("registry.example.com"), "CertificationInput.DeepCopy should not copy CertImage.Repositories")
			Expect(original.CertImage.Repositories[0].Tags[0].Name).To(Equal("latest"), "CertificationInput.DeepCopy should not copy Repository.Tags")
			Expect(original.CertImage.ParsedData.Labels[0].Value).To(Equal("original"), "CertificationInput.DeepCopy should not copy ParsedData.Labels")
			Expect(original.CertImage.ParsedData.Layers[0]).To(Equal("original-layer"), "CertificationInput.DeepCopy should not copy ParsedData.Layers")
			Expect(original.CertImage.ParsedData.UncompressedLayerSizes[0].LayerID).To(Equal("original-layer"), "CertificationInput.DeepCopy should not copy ParsedData.UncompressedLayerSizes")
			Expect(original.CertImage.FreshnessGrades[0].Grade).To(Equal("A"), "CertificationInput.DeepCopy should not copy CertImage.FreshnessGrades")
			Expect(original.TestResults.Results.Passed[0].Name).To(Equal("check"), "CertificationInput.DeepCopy should not copy TestResults.Results.Passed")
			Expect(original.RpmManifest.RPMS[0].Name).To(Equal("original-rpm"), "CertificationInput.DeepCopy should not copy RpmManifest.RPMS")
			Expect(original.Artifacts[0].ImageID).To(BeEmpty(), "CertificationInput.DeepCopy should not copy Artifacts")
		})
	})

	Context("when the input is nil", func() {
		It("returns nil", func() {
			var input *CertificationInput

			Expect(input.DeepCopy()).To(BeNil(), "CertificationInput.DeepCopy should return nil for a nil receiver")
		})
	})

	Context("when nested values are nil", func() {
		It("does not allocate them", func() {
			copied := (&CertificationInput{}).DeepCopy()

			Expect(copied).ToNot(BeNil(), "CertificationInput.DeepCopy should return a non-nil value")
			Expect(copied.CertProject).To(BeNil(), "CertificationInput.DeepCopy should preserve a nil CertProject")
			Expect(copied.CertImage).To(BeNil(), "CertificationInput.DeepCopy should preserve a nil CertImage")
			Expect(copied.TestResults).To(BeNil(), "CertificationInput.DeepCopy should preserve a nil TestResults")
			Expect(copied.RpmManifest).To(BeNil(), "CertificationInput.DeepCopy should preserve a nil RpmManifest")

			copied = (&CertificationInput{CertImage: &CertImage{}}).DeepCopy()

			Expect(copied.CertImage).ToNot(BeNil(), "CertificationInput.DeepCopy should copy a non-nil CertImage")
			Expect(copied.CertImage.ParsedData).To(BeNil(), "CertificationInput.DeepCopy should preserve a nil ParsedData")
		})
	})

	Context("when time-backed types are copied", func() {
		var (
			date       time.Time
			repository *CertRepository
			grade      *FreshnessGrade
		)

		BeforeEach(func() {
			date = time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
			repository = &CertRepository{
				EOLDate:           &date,
				ReleaseCategories: []string{"stable"},
			}
			grade = &FreshnessGrade{
				Grade:     "A",
				StartDate: date,
				EndDate:   date.AddDate(1, 0, 0),
			}
		})

		It("deep-copies time-backed types", func() {
			repositoryCopy := repository.DeepCopy()
			gradeCopy := grade.DeepCopy()

			repositoryCopy.ReleaseCategories[0] = "testing"
			gradeCopy.Grade = "B"

			Expect(repositoryCopy.EOLDate).ToNot(BeIdenticalTo(repository.EOLDate), "CertRepository.DeepCopy should not share the EOLDate pointer")
			Expect(repository.ReleaseCategories[0]).To(Equal("stable"), "CertRepository.DeepCopy should not copy ReleaseCategories")
			Expect(grade.Grade).To(Equal("A"), "FreshnessGrade.DeepCopy should not copy Grade")
		})

		It("returns nil for nil receivers", func() {
			var nilRepository *CertRepository
			var nilGrade *FreshnessGrade

			Expect(nilRepository.DeepCopy()).To(BeNil(), "CertRepository.DeepCopy should return nil for a nil receiver")
			Expect(nilGrade.DeepCopy()).To(BeNil(), "FreshnessGrade.DeepCopy should return nil for a nil receiver")
		})
	})
})
