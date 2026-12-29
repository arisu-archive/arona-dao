package stage

import (
	"encoding/json"
)

type GroundCommandRemoveFromCameraTarget struct {
	GroundCommandBase
	EntityCommandIds []*string `json:"EntityCommandIds"`
}

func (*GroundCommandRemoveFromCameraTarget) isGroundCommand() {}

func (v GroundCommandRemoveFromCameraTarget) MarshalJSON() ([]byte, error) {
	type alias GroundCommandRemoveFromCameraTarget
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "GroundCommandRemoveFromCameraTarget",
		alias:              alias(v),
	})
}
