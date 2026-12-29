package stage

type SpawnPointBase interface {
	isSpawnPointBase()
}

type SpawnPointBaseBase struct {
	GroundPoint
	SpawnAIGroupId       uint16            `json:"SpawnAIGroupId"`
	SpawnConditionIdList []*string         `json:"SpawnConditionIdList"`
	SpawnCommandIdList   []*string         `json:"SpawnCommandIdList"`
	MovePoints           []*SpawnMovePoint `json:"MovePoints"`
}
