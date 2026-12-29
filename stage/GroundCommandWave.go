package stage

import (
	"encoding/json"
)

type GroundCommandWave struct {
	GroundCommandBase
	UniqueId        *string           `json:"UniqueId"`
	ClearCondition  AllClearCondition `json:"ClearCondition"`
	Waves           []*WaveData       `json:"Waves"`
	IsClearLastWave bool              `json:"IsClearLastWave"`
	TotalCount      int32             `json:"TotalCount"`
}

func (*GroundCommandWave) isGroundCommand() {}

func (v GroundCommandWave) MarshalJSON() ([]byte, error) {
	type alias GroundCommandWave
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "GroundCommandWave",
		alias:              alias(v),
	})
}
