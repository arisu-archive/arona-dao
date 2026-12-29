package stage

import (
	"encoding/json"
)

type GroundConditionSectionStarted struct {
	GroundConditionBase
}

func (*GroundConditionSectionStarted) isGroundCondition() {}

func (v GroundConditionSectionStarted) MarshalJSON() ([]byte, error) {
	type alias GroundConditionSectionStarted
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "GroundConditionSectionStarted",
		alias:              alias(v),
	})
}
