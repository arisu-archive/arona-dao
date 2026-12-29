package stage

import (
	"encoding/json"
)

type GroundConditionStartWave struct {
	GroundConditionBase
	UniqueName *string `json:"UniqueName"`
	Step       int32   `json:"Step"`
}

func (*GroundConditionStartWave) isGroundCondition() {}

func (v GroundConditionStartWave) MarshalJSON() ([]byte, error) {
	type alias GroundConditionStartWave
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "GroundConditionStartWave",
		alias:              alias(v),
	})
}
