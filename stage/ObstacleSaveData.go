package stage

type ObstacleSaveData struct {
	UniqueName               *string             `json:"UniqueName"`
	Position                 Vector3             `json:"Position"`
	Forward                  Vector3             `json:"Forward"`
	ActiveEnemyPointIndices  []int32             `json:"ActiveEnemyPointIndices"`
	ActivePlayerPointIndices []int32             `json:"ActivePlayerPointIndices"`
	ConditionIdList          []*string           `json:"ConditionIdList"`
	CommandIdList            []*string           `json:"CommandIdList"`
	SubObstacles             []*ObstacleSaveData `json:"SubObstacles"`
	IsDummy                  bool                `json:"IsDummy"`
}
