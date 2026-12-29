package stage

import (
	"encoding/json"
)

type GroundCommandEndBattle struct {
	GroundCommandBase
	BattleEndType BattleEndType `json:"BattleEndType"`
}

func (*GroundCommandEndBattle) isGroundCommand() {}

func (v GroundCommandEndBattle) MarshalJSON() ([]byte, error) {
	type alias GroundCommandEndBattle
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "GroundCommandEndBattle",
		alias:              alias(v),
	})
}
