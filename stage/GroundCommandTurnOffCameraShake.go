package stage

import (
	"encoding/json"
)

type GroundCommandTurnOffCameraShake struct {
	GroundCommandBase
	TargetCommandId *string `json:"TargetCommandId"`
}

func (*GroundCommandTurnOffCameraShake) isGroundCommand() {}

func (v GroundCommandTurnOffCameraShake) MarshalJSON() ([]byte, error) {
	type alias GroundCommandTurnOffCameraShake
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "GroundCommandTurnOffCameraShake",
		alias:              alias(v),
	})
}
