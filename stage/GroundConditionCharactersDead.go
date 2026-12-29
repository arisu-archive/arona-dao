package stage

import (
	"encoding/json"
)

type GroundConditionCharactersDead struct {
	GroundConditionBase
	DeadCheck                  CharacterDeadCheckType `json:"DeadCheck"`
	CheckSummonedCharacterDead bool                   `json:"CheckSummonedCharacterDead"`
	CheckDelayMilliSecond      int32                  `json:"CheckDelayMilliSecond"`
}

func (*GroundConditionCharactersDead) isGroundCondition() {}

func (v GroundConditionCharactersDead) MarshalJSON() ([]byte, error) {
	type alias GroundConditionCharactersDead
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "GroundConditionCharactersDead",
		alias:              alias(v),
	})
}
