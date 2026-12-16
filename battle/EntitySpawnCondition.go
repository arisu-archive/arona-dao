package battle

type EntitySpawnCondition int32

const (
	EntitySpawnCondition_None                          EntitySpawnCondition = 0
	EntitySpawnCondition_HPRateUnder                   EntitySpawnCondition = 1
	EntitySpawnCondition_HPRateOver                    EntitySpawnCondition = 2
	EntitySpawnCondition_IncludeLogicEffectTemplateId  EntitySpawnCondition = 3
	EntitySpawnCondition_ExcludeLogicEffectTemplateId  EntitySpawnCondition = 4
	EntitySpawnCondition_Rate                          EntitySpawnCondition = 5
	EntitySpawnCondition_IncludeArmorType              EntitySpawnCondition = 6
	EntitySpawnCondition_ExcludeArmorType              EntitySpawnCondition = 7
	EntitySpawnCondition_SkillLevel                    EntitySpawnCondition = 8
	EntitySpawnCondition_IncludeTag                    EntitySpawnCondition = 9
	EntitySpawnCondition_ExcludeTag                    EntitySpawnCondition = 10
	EntitySpawnCondition_UsedExtraSkillCostSameOrOver  EntitySpawnCondition = 11
	EntitySpawnCondition_UsedExtraSkillCostSameOrUnder EntitySpawnCondition = 12
	EntitySpawnCondition_IncludeFormIndex              EntitySpawnCondition = 13
	EntitySpawnCondition_ExcludeFormIndex              EntitySpawnCondition = 14
	EntitySpawnCondition_TargetSideId                  EntitySpawnCondition = 15
)
