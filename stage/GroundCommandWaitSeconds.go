package stage

import (
	"encoding/json"
)

type GroundCommandWaitSeconds struct {
	GroundCommandBase
	Milliseconds int32 `json:"Milliseconds"`
}

func (*GroundCommandWaitSeconds) isGroundCommand() {}

func (v GroundCommandWaitSeconds) MarshalJSON() ([]byte, error) {
	type alias GroundCommandWaitSeconds
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "GroundCommandWaitSeconds",
		alias:              alias(v),
	})
}
