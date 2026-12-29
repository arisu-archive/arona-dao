package stage

import (
	"encoding/json"
)

type SpawnPoint struct {
	SpawnPointBaseBase
	SpawnData SpawnData `json:"SpawnData"`
}

func (*SpawnPoint) isSpawnPointBase() {}

func (v SpawnPoint) MarshalJSON() ([]byte, error) {
	type alias SpawnPoint
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "SpawnPoint",
		alias:              alias(v),
	})
}
