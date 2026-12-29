package stage

import (
	"encoding/json"
)

type GroundConditionCharacterHPChanged struct {
	GroundConditionBase
	TriggerRateUnder int64 `json:"TriggerRateUnder"`
	TriggerRateOver  int64 `json:"TriggerRateOver"`
	TriggerMaxCount  int32 `json:"TriggerMaxCount"`
}

func (*GroundConditionCharacterHPChanged) isGroundCondition() {}

func (v GroundConditionCharacterHPChanged) MarshalJSON() ([]byte, error) {
	type alias GroundConditionCharacterHPChanged
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "GroundConditionCharacterHPChanged",
		alias:              alias(v),
	})
}
