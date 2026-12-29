package stage

import (
	"encoding/json"
)

type GroundCommandForceIdle struct {
	GroundCommandBase
	IsForceIdleOn bool `json:"IsForceIdleOn"`
}

func (*GroundCommandForceIdle) isGroundCommand() {}

func (v GroundCommandForceIdle) MarshalJSON() ([]byte, error) {
	type alias GroundCommandForceIdle
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "GroundCommandForceIdle",
		alias:              alias(v),
	})
}
