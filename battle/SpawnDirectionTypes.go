package battle

type SpawnDirectionTypes int32

const (
	SpawnDirectionTypes_None             SpawnDirectionTypes = 0
	SpawnDirectionTypes_Invoker          SpawnDirectionTypes = 1
	SpawnDirectionTypes_Input            SpawnDirectionTypes = 2
	SpawnDirectionTypes_ToTarget         SpawnDirectionTypes = 3
	SpawnDirectionTypes_AllyToEnemy      SpawnDirectionTypes = 4
	SpawnDirectionTypes_EnemyToAlly      SpawnDirectionTypes = 5
	SpawnDirectionTypes_AliveAllyCenter  SpawnDirectionTypes = 6
	SpawnDirectionTypes_AliveEnemyCenter SpawnDirectionTypes = 7
	SpawnDirectionTypes_WorldPosition    SpawnDirectionTypes = 8
	SpawnDirectionTypes_CasterToTarget   SpawnDirectionTypes = 9
	SpawnDirectionTypes_TargetToCaster   SpawnDirectionTypes = 10
)
