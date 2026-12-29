package stage

import (
	"encoding/json"
)

type GroundCommandSetStatus struct {
	GroundCommandBase
	HeroStatus HeroStatus `json:"heroStatus"`
	IsAdd      bool       `json:"isAdd"`
}

func (*GroundCommandSetStatus) isGroundCommand() {}

func (v GroundCommandSetStatus) MarshalJSON() ([]byte, error) {
	type alias GroundCommandSetStatus
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "GroundCommandSetStatus",
		alias:              alias(v),
	})
}
