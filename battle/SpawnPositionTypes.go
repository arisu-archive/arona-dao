package battle

type SpawnPositionTypes int32

const (
	SpawnPositionTypes_None                         SpawnPositionTypes = 0
	SpawnPositionTypes_Invoker                      SpawnPositionTypes = 1
	SpawnPositionTypes_InputPosition                SpawnPositionTypes = 2
	SpawnPositionTypes_InputBattleEntity            SpawnPositionTypes = 3
	SpawnPositionTypes_AliveAllyCenter              SpawnPositionTypes = 4
	SpawnPositionTypes_AliveEnemyCenter             SpawnPositionTypes = 5
	SpawnPositionTypes_GroundCenter                 SpawnPositionTypes = 6
	SpawnPositionTypes_BattleEntity                 SpawnPositionTypes = 7
	SpawnPositionTypes_WorldPosition                SpawnPositionTypes = 8
	SpawnPositionTypes_SkillCommandSelectedTarget   SpawnPositionTypes = 9
	SpawnPositionTypes_SkillCommandSelectedPosition SpawnPositionTypes = 10
	SpawnPositionTypes_ProcedureTriggeredTarget     SpawnPositionTypes = 11
	SpawnPositionTypes_ProcedureTriggeredPosition   SpawnPositionTypes = 12
)
