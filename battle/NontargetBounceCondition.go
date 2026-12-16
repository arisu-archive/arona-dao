package battle

type NontargetBounceCondition int32

const (
	NontargetBounceCondition_None     NontargetBounceCondition = 0
	NontargetBounceCondition_Obstacle NontargetBounceCondition = 1
	NontargetBounceCondition_Boss     NontargetBounceCondition = 2
	NontargetBounceCondition_Shield   NontargetBounceCondition = 3
)
