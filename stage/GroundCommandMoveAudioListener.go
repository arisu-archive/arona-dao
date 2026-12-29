package stage

import (
	"encoding/json"
)

type GroundCommandMoveAudioListener struct {
	GroundCommandBase
	LocalPosition Vector3 `json:"localPosition"`
}

func (*GroundCommandMoveAudioListener) isGroundCommand() {}

func (v GroundCommandMoveAudioListener) MarshalJSON() ([]byte, error) {
	type alias GroundCommandMoveAudioListener
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "GroundCommandMoveAudioListener",
		alias:              alias(v),
	})
}
