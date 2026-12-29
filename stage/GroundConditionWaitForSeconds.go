package stage

import (
	"encoding/json"
)

type GroundConditionWaitForSeconds struct {
	GroundConditionBase
	Milliseconds int32 `json:"Milliseconds"`
}

func (*GroundConditionWaitForSeconds) isGroundCondition() {}

func (v GroundConditionWaitForSeconds) MarshalJSON() ([]byte, error) {
	type alias GroundConditionWaitForSeconds
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "GroundConditionWaitForSeconds",
		alias:              alias(v),
	})
}
