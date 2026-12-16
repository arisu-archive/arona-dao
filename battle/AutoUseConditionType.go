package battle

type AutoUseConditionType int32

const (
	AutoUseConditionType_None                        AutoUseConditionType = 0
	AutoUseConditionType_Interval                    AutoUseConditionType = 1
	AutoUseConditionType_HpUnder                     AutoUseConditionType = 2
	AutoUseConditionType_HasLogicEffectCategory      AutoUseConditionType = 3
	AutoUseConditionType_AmmoCountUnder              AutoUseConditionType = 4
	AutoUseConditionType_OnAttackIng                 AutoUseConditionType = 5
	AutoUseConditionType_KillTarget                  AutoUseConditionType = 6
	AutoUseConditionType_GainBattleItem              AutoUseConditionType = 7
	AutoUseConditionType_HitLogicEffectCategory      AutoUseConditionType = 8
	AutoUseConditionType_HpOver                      AutoUseConditionType = 9
	AutoUseConditionType_CriticalAttack              AutoUseConditionType = 10
	AutoUseConditionType_CriticalAttacked            AutoUseConditionType = 11
	AutoUseConditionType_Healed                      AutoUseConditionType = 12
	AutoUseConditionType_Dodged                      AutoUseConditionType = 13
	AutoUseConditionType_Blocked                     AutoUseConditionType = 14
	AutoUseConditionType_CoverTime                   AutoUseConditionType = 15
	AutoUseConditionType_UseSkill                    AutoUseConditionType = 16
	AutoUseConditionType_HitLogicEffectGroupId       AutoUseConditionType = 17
	AutoUseConditionType_HitLogicEffectTemplateId    AutoUseConditionType = 18
	AutoUseConditionType_Attacked                    AutoUseConditionType = 19
	AutoUseConditionType_RemoveLogicEffectTemplateId AutoUseConditionType = 20
)
