package stage

import (
	"encoding/json"
)

type GroundCommandStartSection struct {
	GroundCommandBase
	SectionID               int32 `json:"SectionID"`
	SetConditionCommandOnly bool  `json:"SetConditionCommandOnly"`
}

func (*GroundCommandStartSection) isGroundCommand() {}

func (v GroundCommandStartSection) MarshalJSON() ([]byte, error) {
	type alias GroundCommandStartSection
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "GroundCommandStartSection",
		alias:              alias(v),
	})
}
