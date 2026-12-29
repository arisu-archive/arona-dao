package stage

import (
	"encoding/json"
)

type GroundCommandHideHPBar struct {
	GroundCommandBase
	IsShow bool `json:"IsShow"`
}

func (*GroundCommandHideHPBar) isGroundCommand() {}

func (v GroundCommandHideHPBar) MarshalJSON() ([]byte, error) {
	type alias GroundCommandHideHPBar
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "GroundCommandHideHPBar",
		alias:              alias(v),
	})
}
