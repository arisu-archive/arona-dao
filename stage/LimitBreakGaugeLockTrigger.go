package stage

type LimitBreakGaugeLockTrigger int32

const (
	LimitBreakGaugeLockTrigger_Invalid                                LimitBreakGaugeLockTrigger = 0
	LimitBreakGaugeLockTrigger_WhileAnyCharacterInGroupHasBuffGroupId LimitBreakGaugeLockTrigger = 10
)
