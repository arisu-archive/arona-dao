package battle

type SameAuraCheckCondition int32

const (
	SameAuraCheckCondition_None                SameAuraCheckCondition = 0
	SameAuraCheckCondition_SameInvokerEntityId SameAuraCheckCondition = 1
	SameAuraCheckCondition_SameInvokerTeam     SameAuraCheckCondition = 2
	SameAuraCheckCondition_SameSkillId         SameAuraCheckCondition = 4
	SameAuraCheckCondition_SameSkillEntityName SameAuraCheckCondition = 8
	SameAuraCheckCondition_All                 SameAuraCheckCondition = 15
)
