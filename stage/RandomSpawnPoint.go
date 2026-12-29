package stage

import (
	"encoding/json"
)

type RandomSpawnPoint struct {
	SpawnPointBaseBase
	Delay           int64              `json:"Delay"`
	SpawnList       []*RandomSpawnData `json:"SpawnList"`
	RandomAmountSum int64              `json:"RandomAmountSum"`
}

func (*RandomSpawnPoint) isSpawnPointBase() {}

func (v RandomSpawnPoint) MarshalJSON() ([]byte, error) {
	type alias RandomSpawnPoint
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "RandomSpawnPoint",
		alias:              alias(v),
	})
}
