package stage

import (
	"encoding/json"
)

type GroundCommandForceMoveToFormationBeacon struct {
	GroundCommandBase
	IsInstantMove            bool    `json:"IsInstantMove"`
	IsInterruptCurrentAction bool    `json:"IsInterruptCurrentAction"`
	KeepRelativePosition     bool    `json:"KeepRelativePosition"`
	DatumPointBeforeMove     Vector2 `json:"DatumPointBeforeMove"`
	DatumPointAfterMove      Vector2 `json:"DatumPointAfterMove"`
}

func (*GroundCommandForceMoveToFormationBeacon) isGroundCommand() {}

func (v GroundCommandForceMoveToFormationBeacon) MarshalJSON() ([]byte, error) {
	type alias GroundCommandForceMoveToFormationBeacon
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "GroundCommandForceMoveToFormationBeacon",
		alias:              alias(v),
	})
}
