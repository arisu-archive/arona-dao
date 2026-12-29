package stage

import (
	"encoding/json"
)

type GroundConditionClearedWaves struct {
	GroundConditionBase
	UniqueName *string `json:"UniqueName"`
	Waves      []int32 `json:"Waves"`
}

func (*GroundConditionClearedWaves) isGroundCondition() {}

func (v GroundConditionClearedWaves) MarshalJSON() ([]byte, error) {
	type alias GroundConditionClearedWaves
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "GroundConditionClearedWaves",
		alias:              alias(v),
	})
}
