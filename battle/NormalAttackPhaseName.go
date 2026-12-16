package battle

type NormalAttackPhaseName int32

const (
	NormalAttackPhaseName_AttackEnter      NormalAttackPhaseName = 0
	NormalAttackPhaseName_Reload           NormalAttackPhaseName = 1
	NormalAttackPhaseName_AttackStart      NormalAttackPhaseName = 3
	NormalAttackPhaseName_AttackIng        NormalAttackPhaseName = 4
	NormalAttackPhaseName_AttackBurstDelay NormalAttackPhaseName = 5
	NormalAttackPhaseName_AttackFinish     NormalAttackPhaseName = 6
	NormalAttackPhaseName_MountWeapon      NormalAttackPhaseName = 7
	NormalAttackPhaseName_UnmountWeapon    NormalAttackPhaseName = 8
	NormalAttackPhaseName_SearchNewTarget  NormalAttackPhaseName = 2147483646
	NormalAttackPhaseName_ExitNormalAttack NormalAttackPhaseName = 2147483647
)
