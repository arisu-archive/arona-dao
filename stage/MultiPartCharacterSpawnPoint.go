package stage

import (
	"encoding/json"
)

type MultiPartCharacterSpawnPoint struct {
	SpawnPointBaseBase
	MainSpawnData SpawnData                `json:"MainSpawnData"`
	SubSpawnData  []*SubPartDummySpawnData `json:"SubSpawnData"`
}

func (*MultiPartCharacterSpawnPoint) isSpawnPointBase() {}

func (v MultiPartCharacterSpawnPoint) MarshalJSON() ([]byte, error) {
	type alias MultiPartCharacterSpawnPoint
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "MultiPartCharacterSpawnPoint",
		alias:              alias(v),
	})
}
