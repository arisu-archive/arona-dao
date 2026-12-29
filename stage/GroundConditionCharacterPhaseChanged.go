package stage

import (
	"encoding/json"
)

type GroundConditionCharacterPhaseChanged struct {
	GroundConditionBase
	Phase           int32 `json:"Phase"`
	MaxTriggerCount int32 `json:"MaxTriggerCount"`
}

func (*GroundConditionCharacterPhaseChanged) isGroundCondition() {}

func (v GroundConditionCharacterPhaseChanged) MarshalJSON() ([]byte, error) {
	type alias GroundConditionCharacterPhaseChanged
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "GroundConditionCharacterPhaseChanged",
		alias:              alias(v),
	})
}
