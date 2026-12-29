package stage

import (
	"encoding/json"
)

type GroundCommandAddToCameraTarget struct {
	GroundCommandBase
	EntityCommandIds []*string `json:"EntityCommandIds"`
}

func (*GroundCommandAddToCameraTarget) isGroundCommand() {}

func (v GroundCommandAddToCameraTarget) MarshalJSON() ([]byte, error) {
	type alias GroundCommandAddToCameraTarget
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "GroundCommandAddToCameraTarget",
		alias:              alias(v),
	})
}
