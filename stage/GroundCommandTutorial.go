package stage

import (
	"encoding/json"
)

type GroundCommandTutorial struct {
	GroundCommandBase
	CharacterId int64 `json:"CharacterId"`
}

func (*GroundCommandTutorial) isGroundCommand() {}

func (v GroundCommandTutorial) MarshalJSON() ([]byte, error) {
	type alias GroundCommandTutorial
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "GroundCommandTutorial",
		alias:              alias(v),
	})
}
