package battle

type AutoUseRuleDAO struct {
	ConditionType          AutoUseConditionType      `json:"ConditionType"`
	ConditionArgument      *string                   `json:"ConditionArgument"`
	ConditionCheckTarget   ModifierCheckTarget       `json:"ConditionCheckTarget"`
	CoolTimeNotTrigger     int64                     `json:"CoolTimeNotTrigger"`
	TryCount               int32                     `json:"TryCount"`
	ResetTryCountUseSkill  bool                      `json:"ResetTryCountUseSkill"`
	TriggerRate            int32                     `json:"TriggerRate"`
	MaxTriggerCount        int32                     `json:"MaxTriggerCount"`
	CheckMountStatus       bool                      `json:"CheckMountStatus"`
	TryToUseSkillModifiers []SkillAbilityModifierDAO `json:"TryToUseSkillModifiers"`
	IsValid                bool                      `json:"IsValid"`
}
