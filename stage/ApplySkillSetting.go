package stage

type ApplySkillSetting struct {
	GaugeBarRate      int64     `json:"GaugeBarRate"`
	SkillToUse        SkillInfo `json:"SkillToUse"`
	MaxApplyCount     int32     `json:"MaxApplyCount"`
	CurrentApplyCount int32     `json:"CurrentApplyCount"`
	IsResetCondition  bool      `json:"IsResetCondition"`
}
