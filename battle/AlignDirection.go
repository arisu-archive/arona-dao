package battle

type AlignDirection int32

const (
	AlignDirection_None            AlignDirection = 0
	AlignDirection_EffectBone      AlignDirection = 1
	AlignDirection_Target          AlignDirection = 2
	AlignDirection_Caster          AlignDirection = 3
	AlignDirection_TargetToCaster  AlignDirection = 4
	AlignDirection_CasterToTarget  AlignDirection = 5
	AlignDirection_EntityDirection AlignDirection = 6
	AlignDirection_Identity        AlignDirection = 7
)
