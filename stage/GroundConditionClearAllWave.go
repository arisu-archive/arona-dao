package stage

import (
	"encoding/json"
)

type GroundConditionClearAllWave struct {
	GroundConditionBase
	UniqueName *string `json:"UniqueName"`
}

func (*GroundConditionClearAllWave) isGroundCondition() {}

func (v GroundConditionClearAllWave) MarshalJSON() ([]byte, error) {
	type alias GroundConditionClearAllWave
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "GroundConditionClearAllWave",
		alias:              alias(v),
	})
}
