package battle

type NormalAttackCondition int32

const (
	NormalAttackCondition_None                   NormalAttackCondition = 0
	NormalAttackCondition_IsWeaponMounted        NormalAttackCondition = 1
	NormalAttackCondition_MoveEndRequired        NormalAttackCondition = 2
	NormalAttackCondition_TargetNotAvailable     NormalAttackCondition = 3
	NormalAttackCondition_ForceMoveCommandExists NormalAttackCondition = 4
	NormalAttackCondition_BulletEmpty            NormalAttackCondition = 5
	NormalAttackCondition_BurstRoundOver         NormalAttackCondition = 6
	NormalAttackCondition_PublicSkillEnabled     NormalAttackCondition = 7
	NormalAttackCondition_FormConversionRequired NormalAttackCondition = 8
	NormalAttackCondition_IsOrderByRandom        NormalAttackCondition = 9
)
