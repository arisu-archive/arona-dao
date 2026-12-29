package stage

import (
	"encoding/json"
)

type GroundCommandWaveLoop struct {
	GroundCommandBase
	UniqueId *string     `json:"UniqueId"`
	Waves    []*WaveData `json:"Waves"`
}

func (*GroundCommandWaveLoop) isGroundCommand() {}

func (v GroundCommandWaveLoop) MarshalJSON() ([]byte, error) {
	type alias GroundCommandWaveLoop
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "GroundCommandWaveLoop",
		alias:              alias(v),
	})
}
