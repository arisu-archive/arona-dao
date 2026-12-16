package battle

type SkillToTargetDistributeType int32

const (
	SkillToTargetDistributeType_None             SkillToTargetDistributeType = 0
	SkillToTargetDistributeType_EachToEachTarget SkillToTargetDistributeType = 1
	SkillToTargetDistributeType_AllToOneTarget   SkillToTargetDistributeType = 2
	SkillToTargetDistributeType_OneToAllTarget   SkillToTargetDistributeType = 3
)
