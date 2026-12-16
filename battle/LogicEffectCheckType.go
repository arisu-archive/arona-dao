package battle

type LogicEffectCheckType int32

const (
	LogicEffectCheckType_None                LogicEffectCheckType = 0
	LogicEffectCheckType_LogicEffectTemplate LogicEffectCheckType = 1
	LogicEffectCheckType_LogicEffectGroupId  LogicEffectCheckType = 2
	LogicEffectCheckType_LogicEffectCategory LogicEffectCheckType = 3
)
