package battle

type DamageByHitTriggerType int32

const (
	DamageByHitTriggerType_None    DamageByHitTriggerType = 0
	DamageByHitTriggerType_Damaged DamageByHitTriggerType = 1
	DamageByHitTriggerType_Healed  DamageByHitTriggerType = 2
)
