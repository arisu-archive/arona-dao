package stage

import (
	"encoding/json"
)

type GroundCommandChangeLookTarget struct {
	GroundCommandBase
	TargetCommandIds []*string `json:"targetCommandIds"`
	MinDistance      float32   `json:"minDistance"`
	MaxDistance      float32   `json:"maxDistance"`
	MoveInstantly    bool      `json:"moveInstantly"`
}

func (*GroundCommandChangeLookTarget) isGroundCommand() {}

func (v GroundCommandChangeLookTarget) MarshalJSON() ([]byte, error) {
	type alias GroundCommandChangeLookTarget
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "GroundCommandChangeLookTarget",
		alias:              alias(v),
	})
}
