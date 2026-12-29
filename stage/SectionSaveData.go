package stage

type SectionSaveData struct {
	SectionID                int32                   `json:"SectionID"`
	Position                 Vector3                 `json:"Position"`
	Events                   []*GroundEvent          `json:"Events"`
	Obstacles                []*ObstacleSaveData     `json:"Obstacles"`
	EnemySpawnPointGroupList []*EnemySpawnPointGroup `json:"EnemySpawnPointGroupList"`
}
