package stage

import (
	"encoding/json"
)

type GroundCommandSetCheckSpawnPositionNotMovingArea struct {
	GroundCommandBase
	SetActive                 bool    `json:"SetActive"`
	TargetMovingAreaCommandId *string `json:"TargetMovingAreaCommandId"`
}

func (*GroundCommandSetCheckSpawnPositionNotMovingArea) isGroundCommand() {}

func (v GroundCommandSetCheckSpawnPositionNotMovingArea) MarshalJSON() ([]byte, error) {
	type alias GroundCommandSetCheckSpawnPositionNotMovingArea
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "GroundCommandSetCheckSpawnPositionNotMovingArea",
		alias:              alias(v),
	})
}
