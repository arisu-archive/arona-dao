package battle

type SkillApplyType int32

const (
	SkillApplyType_None          SkillApplyType = 0
	SkillApplyType_Direct        SkillApplyType = 2
	SkillApplyType_Hitscan       SkillApplyType = 4
	SkillApplyType_AlwaysBlocked SkillApplyType = 5
)
