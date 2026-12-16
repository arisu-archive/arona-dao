package battle

type DamageByHitRemoveCondition int32

const (
	DamageByHitRemoveCondition_None             DamageByHitRemoveCondition = 0
	DamageByHitRemoveCondition_HpRateOver       DamageByHitRemoveCondition = 1
	DamageByHitRemoveCondition_HpRateUnder      DamageByHitRemoveCondition = 2
	DamageByHitRemoveCondition_TriggerCountOver DamageByHitRemoveCondition = 3
)
