package stage

import (
	"encoding/json"
)

type GroundCommandPlayTransition struct {
	GroundCommandBase
	ResourceName *string `json:"resourceName"`
	IsUI         bool    `json:"IsUI"`
}

func (*GroundCommandPlayTransition) isGroundCommand() {}

func (v GroundCommandPlayTransition) MarshalJSON() ([]byte, error) {
	type alias GroundCommandPlayTransition
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "GroundCommandPlayTransition",
		alias:              alias(v),
	})
}
