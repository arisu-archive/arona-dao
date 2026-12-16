package battle

type EntitySpawnRule int32

const (
	EntitySpawnRule_SpawnAll             EntitySpawnRule = 0
	EntitySpawnRule_SpawnOnlyOne         EntitySpawnRule = 1
	EntitySpawnRule_SpawnOnlyOnePerFrame EntitySpawnRule = 2
)
