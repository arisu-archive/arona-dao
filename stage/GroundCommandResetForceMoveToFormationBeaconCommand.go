package stage

import (
	"encoding/json"
)

type GroundCommandResetForceMoveToFormationBeaconCommand struct {
	GroundCommandBase
	IsInstantMove            bool `json:"IsInstantMove"`
	IsInterruptCurrentAction bool `json:"IsInterruptCurrentAction"`
}

func (*GroundCommandResetForceMoveToFormationBeaconCommand) isGroundCommand() {}

func (v GroundCommandResetForceMoveToFormationBeaconCommand) MarshalJSON() ([]byte, error) {
	type alias GroundCommandResetForceMoveToFormationBeaconCommand
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "GroundCommandResetForceMoveToFormationBeaconCommand",
		alias:              alias(v),
	})
}
