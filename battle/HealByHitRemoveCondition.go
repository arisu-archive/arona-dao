package battle

type HealByHitRemoveCondition int32

const (
	HealByHitRemoveCondition_None             HealByHitRemoveCondition = 0
	HealByHitRemoveCondition_HpRateOver       HealByHitRemoveCondition = 1
	HealByHitRemoveCondition_HpRateUnder      HealByHitRemoveCondition = 2
	HealByHitRemoveCondition_TriggerCountOver HealByHitRemoveCondition = 3
)
