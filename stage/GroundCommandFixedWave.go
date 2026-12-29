package stage

import (
	"encoding/json"
)

type GroundCommandFixedWave struct {
	GroundCommandBase
	UniqueId   *string          `json:"UniqueId"`
	FixedWaves []*FixedWaveData `json:"FixedWaves"`
}

func (*GroundCommandFixedWave) isGroundCommand() {}

func (v GroundCommandFixedWave) MarshalJSON() ([]byte, error) {
	type alias GroundCommandFixedWave
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "GroundCommandFixedWave",
		alias:              alias(v),
	})
}
