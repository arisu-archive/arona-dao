package battle

type LogicEffectEndCondition int32

const (
	LogicEffectEndCondition_None            LogicEffectEndCondition = 0
	LogicEffectEndCondition_Duration        LogicEffectEndCondition = 1
	LogicEffectEndCondition_ReloadCount     LogicEffectEndCondition = 2
	LogicEffectEndCondition_AmmoCount       LogicEffectEndCondition = 3
	LogicEffectEndCondition_AmmoHit         LogicEffectEndCondition = 4
	LogicEffectEndCondition_UseExSkillCount LogicEffectEndCondition = 5
)
