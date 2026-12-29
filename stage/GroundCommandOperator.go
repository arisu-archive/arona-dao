package stage

import (
	"encoding/json"
)

type GroundCommandOperator struct {
	GroundCommandBase
	GroupId *string `json:"GroupId"`
}

func (*GroundCommandOperator) isGroundCommand() {}

func (v GroundCommandOperator) MarshalJSON() ([]byte, error) {
	type alias GroundCommandOperator
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "GroundCommandOperator",
		alias:              alias(v),
	})
}
