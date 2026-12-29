package stage

import (
	"encoding/json"
)

type GroundConditionBattleStarted struct {
	GroundConditionBase
}

func (*GroundConditionBattleStarted) isGroundCondition() {}

func (v GroundConditionBattleStarted) MarshalJSON() ([]byte, error) {
	type alias GroundConditionBattleStarted
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "GroundConditionBattleStarted",
		alias:              alias(v),
	})
}
