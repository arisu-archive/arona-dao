package stage

type WaveData struct {
	SpawnPointCommandId *string `json:"SpawnPointCommandId"`
	EndCount            int32   `json:"EndCount"`
	WaveDelay           int64   `json:"WaveDelay"`
	StartOperator       *string `json:"StartOperator"`
	ClearOperator       *string `json:"ClearOperator"`
	SpawnDelay          int64   `json:"SpawnDelay"`
}
