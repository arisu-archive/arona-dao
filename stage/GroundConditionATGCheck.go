package stage

import (
	"encoding/json"
)

type GroundConditionATGCheck struct {
	GroundConditionBase
	Min             int64 `json:"Min"`
	Max             int64 `json:"Max"`
	MaxTriggerCount int32 `json:"MaxTriggerCount"`
}

func (*GroundConditionATGCheck) isGroundCondition() {}

func (v GroundConditionATGCheck) MarshalJSON() ([]byte, error) {
	type alias GroundConditionATGCheck
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "GroundConditionATGCheck",
		alias:              alias(v),
	})
}
