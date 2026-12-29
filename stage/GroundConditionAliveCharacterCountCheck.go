package stage

import (
	"encoding/json"
)

type GroundConditionAliveCharacterCountCheck struct {
	GroundConditionBase
	AliveCharacterCount int32 `json:"AliveCharacterCount"`
	TriggerMaxCount     int32 `json:"TriggerMaxCount"`
}

func (*GroundConditionAliveCharacterCountCheck) isGroundCondition() {}

func (v GroundConditionAliveCharacterCountCheck) MarshalJSON() ([]byte, error) {
	type alias GroundConditionAliveCharacterCountCheck
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "GroundConditionAliveCharacterCountCheck",
		alias:              alias(v),
	})
}
