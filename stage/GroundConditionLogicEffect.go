package stage

import (
	"encoding/json"
)

type GroundConditionLogicEffect struct {
	GroundConditionBase
	LogicEffectGroupId *string `json:"LogicEffectGroupId"`
	TriggerMaxCount    int32   `json:"TriggerMaxCount"`
	TriggerCooltime    int64   `json:"TriggerCooltime"`
}

func (*GroundConditionLogicEffect) isGroundCondition() {}

func (v GroundConditionLogicEffect) MarshalJSON() ([]byte, error) {
	type alias GroundConditionLogicEffect
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "GroundConditionLogicEffect",
		alias:              alias(v),
	})
}
