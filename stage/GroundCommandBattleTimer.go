package stage

import (
	"encoding/json"
)

type GroundCommandBattleTimer struct {
	GroundCommandBase
	Stop bool `json:"Stop"`
}

func (*GroundCommandBattleTimer) isGroundCommand() {}

func (v GroundCommandBattleTimer) MarshalJSON() ([]byte, error) {
	type alias GroundCommandBattleTimer
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "GroundCommandBattleTimer",
		alias:              alias(v),
	})
}
