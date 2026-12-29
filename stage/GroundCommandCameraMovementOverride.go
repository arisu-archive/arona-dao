package stage

import (
	"encoding/json"
)

type GroundCommandCameraMovementOverride struct {
	GroundCommandBase
	CameraAccelerate float32 `json:"CameraAccelerate"`
	MaxCameraSpeed   float32 `json:"MaxCameraSpeed"`
}

func (*GroundCommandCameraMovementOverride) isGroundCommand() {}

func (v GroundCommandCameraMovementOverride) MarshalJSON() ([]byte, error) {
	type alias GroundCommandCameraMovementOverride
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "GroundCommandCameraMovementOverride",
		alias:              alias(v),
	})
}
