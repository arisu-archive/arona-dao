package battle

type TargetSortCriteria int32

const (
	TargetSortCriteria_None                     TargetSortCriteria = 0
	TargetSortCriteria_CurrentHP                TargetSortCriteria = 1
	TargetSortCriteria_MaxHP                    TargetSortCriteria = 2
	TargetSortCriteria_HPRate                   TargetSortCriteria = 3
	TargetSortCriteria_Distance                 TargetSortCriteria = 4
	TargetSortCriteria_AttackPower              TargetSortCriteria = 5
	TargetSortCriteria_DefensePower             TargetSortCriteria = 6
	TargetSortCriteria_BuffCount                TargetSortCriteria = 7
	TargetSortCriteria_DebuffCount              TargetSortCriteria = 8
	TargetSortCriteria_CrowdControlCount        TargetSortCriteria = 9
	TargetSortCriteria_LogicEffectTemplateCount TargetSortCriteria = 10
	TargetSortCriteria_Stat                     TargetSortCriteria = 11
	TargetSortCriteria_SummonedTime             TargetSortCriteria = 12
	TargetSortCriteria_All                      TargetSortCriteria = 13
)
