package battle

type PassiveSkillTargetType int32

const (
	PassiveSkillTargetType_None                        PassiveSkillTargetType = 0
	PassiveSkillTargetType_UseTriggerSource            PassiveSkillTargetType = 1
	PassiveSkillTargetType_UseTriggerTarget            PassiveSkillTargetType = 2
	PassiveSkillTargetType_UseSkillEntityTargetingRule PassiveSkillTargetType = 3
	PassiveSkillTargetType_UseTriggerTargetExceptSelf  PassiveSkillTargetType = 4
)
