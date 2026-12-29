package stage

import (
	"encoding/json"
)

type GroundCommandActivateArea struct {
	GroundCommandBase
	AreaConditionIdToActivate *string `json:"AreaConditionIdToActivate"`
}

func (*GroundCommandActivateArea) isGroundCommand() {}

func (v GroundCommandActivateArea) MarshalJSON() ([]byte, error) {
	type alias GroundCommandActivateArea
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "GroundCommandActivateArea",
		alias:              alias(v),
	})
}
