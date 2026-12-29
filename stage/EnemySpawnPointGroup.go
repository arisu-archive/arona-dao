package stage

type EnemySpawnPointGroup struct {
	GroupName   *string          `json:"GroupName"`
	SpawnPoints []SpawnPointBase `json:"SpawnPoints"`
}
