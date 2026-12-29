package stage

import (
	"encoding/json"
)

type GroundCommandWaitForceMovePlayer struct {
	GroundCommandBase
	ForceIdleOnArrival bool `json:"ForceIdleOnArrival"`
	ForceHoldOnArrival bool `json:"ForceHoldOnArrival"`
}

func (*GroundCommandWaitForceMovePlayer) isGroundCommand() {}

func (v GroundCommandWaitForceMovePlayer) MarshalJSON() ([]byte, error) {
	type alias GroundCommandWaitForceMovePlayer
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "GroundCommandWaitForceMovePlayer",
		alias:              alias(v),
	})
}
