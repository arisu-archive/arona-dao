package stage

import (
	"encoding/json"
)

type GroundCommandShowEnemyCountUI struct {
	GroundCommandBase
	Show bool `json:"Show"`
}

func (*GroundCommandShowEnemyCountUI) isGroundCommand() {}

func (v GroundCommandShowEnemyCountUI) MarshalJSON() ([]byte, error) {
	type alias GroundCommandShowEnemyCountUI
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "GroundCommandShowEnemyCountUI",
		alias:              alias(v),
	})
}
