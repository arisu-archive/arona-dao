package battle

type DamageRatioApplyType int32

const (
	DamageRatioApplyType_None   DamageRatioApplyType = 0
	DamageRatioApplyType_Both   DamageRatioApplyType = 1
	DamageRatioApplyType_Caster DamageRatioApplyType = 2
	DamageRatioApplyType_Target DamageRatioApplyType = 3
)
