package stage

import (
	"encoding/json"
)

type GroundConditionCheckRandomNumber struct {
	GroundConditionBase
	NumberToCheck   int32 `json:"NumberToCheck"`
	MaxTriggerCount int32 `json:"MaxTriggerCount"`
}

func (*GroundConditionCheckRandomNumber) isGroundCondition() {}

func (v GroundConditionCheckRandomNumber) MarshalJSON() ([]byte, error) {
	type alias GroundConditionCheckRandomNumber
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "GroundConditionCheckRandomNumber",
		alias:              alias(v),
	})
}
