package battle

type VisualSkillEntityDAO struct {
	StartPositionSetting   PositionSetting  `json:"StartPositionSetting"`
	EndPositionSetting     PositionSetting  `json:"EndPositionSetting"`
	FacingType             FacingTargetType `json:"FacingType"`
	StartDelaySecond       float32          `json:"StartDelaySecond"`
	MaxDurationSecond      float32          `json:"MaxDurationSecond"`
	DestroyDelaySecond     float32          `json:"DestroyDelaySecond"`
	PrefabPath             *string          `json:"PrefabPath"`
	KeepVisualUntilArrival bool             `json:"KeepVisualUntilArrival"`
}
