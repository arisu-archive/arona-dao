package stage

import (
	"encoding/json"
)

type GroundConditionStatusCheck struct {
	GroundConditionBase
	StatusToCheck   HeroStatus `json:"StatusToCheck"`
	MaxTriggerCount int32      `json:"MaxTriggerCount"`
}

func (*GroundConditionStatusCheck) isGroundCondition() {}

func (v GroundConditionStatusCheck) MarshalJSON() ([]byte, error) {
	type alias GroundConditionStatusCheck
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "GroundConditionStatusCheck",
		alias:              alias(v),
	})
}
