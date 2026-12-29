package stage

import (
	"encoding/json"
)

type GroundCommandCameraShake struct {
	GroundCommandBase
	StartDelay   float32 `json:"StartDelay"`
	Duration     float32 `json:"Duration"`
	Intensity    Vector3 `json:"Intensity"`
	YawPitchRoll Vector3 `json:"YawPitchRoll"`
	CurvePath    *string `json:"curvePath"`
	Loop         bool    `json:"Loop"`
}

func (*GroundCommandCameraShake) isGroundCommand() {}

func (v GroundCommandCameraShake) MarshalJSON() ([]byte, error) {
	type alias GroundCommandCameraShake
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "GroundCommandCameraShake",
		alias:              alias(v),
	})
}
