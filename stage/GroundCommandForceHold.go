package stage

import (
	"encoding/json"
)

type GroundCommandForceHold struct {
	GroundCommandBase
	AllowBattleItemMove bool `json:"AllowBattleItemMove"`
	IsHold              bool `json:"IsHold"`
}

func (*GroundCommandForceHold) isGroundCommand() {}

func (v GroundCommandForceHold) MarshalJSON() ([]byte, error) {
	type alias GroundCommandForceHold
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "GroundCommandForceHold",
		alias:              alias(v),
	})
}
