package stage

import (
	"encoding/json"
)

type GroundCommandForceMoveToGroundPoint struct {
	GroundCommandBase
	IsInstantMove             bool    `json:"IsInstantMove"`
	IsInterruptCurrentAction  bool    `json:"IsInterruptCurrentAction"`
	PointCommandID            *string `json:"PointCommandID"`
	IsCommandWaitForMoveStart bool    `json:"IsCommandWaitForMoveStart"`
	IsCommandWaitForMoveEnd   bool    `json:"IsCommandWaitForMoveEnd"`
	UseGroundPointDirection   bool    `json:"UseGroundPointDirection"`
}

func (*GroundCommandForceMoveToGroundPoint) isGroundCommand() {}

func (v GroundCommandForceMoveToGroundPoint) MarshalJSON() ([]byte, error) {
	type alias GroundCommandForceMoveToGroundPoint
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "GroundCommandForceMoveToGroundPoint",
		alias:              alias(v),
	})
}
