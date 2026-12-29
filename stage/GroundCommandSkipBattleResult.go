package stage

import (
	"encoding/json"
)

type GroundCommandSkipBattleResult struct {
	GroundCommandBase
}

func (*GroundCommandSkipBattleResult) isGroundCommand() {}

func (v GroundCommandSkipBattleResult) MarshalJSON() ([]byte, error) {
	type alias GroundCommandSkipBattleResult
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "GroundCommandSkipBattleResult",
		alias:              alias(v),
	})
}
