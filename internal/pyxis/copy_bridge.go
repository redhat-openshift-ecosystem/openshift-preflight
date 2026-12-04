package pyxis

import "slices"

// DeepCopyInto copies FreshnessGrade, whose time.Time fields are value types.
func (in *FreshnessGrade) DeepCopyInto(out *FreshnessGrade) {
	*out = *in
}

// DeepCopy returns an independent copy of in.
func (in *FreshnessGrade) DeepCopy() *FreshnessGrade {
	if in == nil {
		return nil
	}

	out := new(FreshnessGrade)
	in.DeepCopyInto(out)
	return out
}

// DeepCopyInto copies CertRepository, whose time.Time pointer is not handled
// by deepcopy-gen.
func (in *CertRepository) DeepCopyInto(out *CertRepository) {
	*out = *in
	if in.EOLDate != nil {
		date := *in.EOLDate
		out.EOLDate = &date
	}
	out.ReleaseCategories = slices.Clone(in.ReleaseCategories)
}

// DeepCopy returns an independent copy of in.
func (in *CertRepository) DeepCopy() *CertRepository {
	if in == nil {
		return nil
	}

	out := new(CertRepository)
	in.DeepCopyInto(out)
	return out
}
