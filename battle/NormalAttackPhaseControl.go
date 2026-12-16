package battle

type NormalAttackPhaseControl struct {
	Condition       NormalAttackCondition `json:"Condition"`
	ConditionSecond NormalAttackCondition `json:"ConditionSecond"`
	NextPhase       NormalAttackPhaseName `json:"NextPhase"`
}
