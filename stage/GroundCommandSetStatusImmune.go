package stage

import (
	"encoding/json"
)

type GroundCommandSetStatusImmune struct {
	GroundCommandBase
	HeroStatus HeroStatus `json:"heroStatus"`
	IsAdd      bool       `json:"isAdd"`
}

func (*GroundCommandSetStatusImmune) isGroundCommand() {}

func (v GroundCommandSetStatusImmune) MarshalJSON() ([]byte, error) {
	type alias GroundCommandSetStatusImmune
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "GroundCommandSetStatusImmune",
		alias:              alias(v),
	})
}
