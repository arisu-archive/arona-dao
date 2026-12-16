package battle

type DamageOverTimeRemoveCondition int32

const (
	DamageOverTimeRemoveCondition_None        DamageOverTimeRemoveCondition = 0
	DamageOverTimeRemoveCondition_HpRateOver  DamageOverTimeRemoveCondition = 1
	DamageOverTimeRemoveCondition_HpRateUnder DamageOverTimeRemoveCondition = 2
)
