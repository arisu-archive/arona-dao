package stage

import (
	"encoding/json"
)

type GroundCommandLocateCamera struct {
	GroundCommandBase
	ID                         int32            `json:"ID"`
	MaxCameraSpeed             float32          `json:"MaxCameraSpeed"`
	RotationSpeed              float32          `json:"RotationSpeed"`
	ZoomSpeed                  float32          `json:"ZoomSpeed"`
	RailPoints                 []*RailPointInfo `json:"RailPoints"`
	CameraIndex                int32            `json:"CameraIndex"`
	DontDestroyOptionalCameras bool             `json:"DontDestroyOptionalCameras"`
}

func (*GroundCommandLocateCamera) isGroundCommand() {}

func (v GroundCommandLocateCamera) MarshalJSON() ([]byte, error) {
	type alias GroundCommandLocateCamera
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "GroundCommandLocateCamera",
		alias:              alias(v),
	})
}
