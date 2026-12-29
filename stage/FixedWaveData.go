package stage

type FixedWaveData struct {
	SpawnPointCommandId *string    `json:"SpawnPointCommandId"`
	TotalCount          int32      `json:"TotalCount"`
	FixedSpawnCount     int32      `json:"FixedSpawnCount"`
	WaveDelay           int64      `json:"WaveDelay"`
	SpawnCycle          SpawnCycle `json:"SpawnCycle"`
}
