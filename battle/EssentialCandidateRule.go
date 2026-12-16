package battle

type EssentialCandidateRule struct {
	TargetSide      TargetSideId     `json:"TargetSide"`
	TargetingType   TargetingType    `json:"TargetingType"`
	ApplyEntityType TargetEntityType `json:"ApplyEntityType"`
	MaxTargetCount  int32            `json:"MaxTargetCount"`
}

func (EssentialCandidateRule) MemoryPackUnmanaged() {}
