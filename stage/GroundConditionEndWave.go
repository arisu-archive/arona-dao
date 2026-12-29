package stage

import (
	"encoding/json"
)

type GroundConditionEndWave struct {
	GroundConditionBase
	UniqueName *string `json:"UniqueName"`
	Step       int32   `json:"Step"`
}

func (*GroundConditionEndWave) isGroundCondition() {}

func (v GroundConditionEndWave) MarshalJSON() ([]byte, error) {
	type alias GroundConditionEndWave
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "GroundConditionEndWave",
		alias:              alias(v),
	})
}
