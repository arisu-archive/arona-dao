package battle

import (
	"encoding/json"
)

type StackDamageEffectDAO struct {
	LogicEffectDAOBase
	StackCountGroupId                *string `json:"StackCountGroupId"`
	ActuateStackCount                int32   `json:"ActuateStackCount"`
	ActuateGroupId                   *string `json:"ActuateGroupId"`
	ApplyLogicEffectGroupId01        *string `json:"ApplyLogicEffectGroupId01"`
	MinApplyStackCount01             int32   `json:"MinApplyStackCount01"`
	DefaultDistributeRate01          int64   `json:"DefaultDistributeRate01"`
	AddDistributeRatePerStackCount01 int64   `json:"AddDistributeRatePerStackCount01"`
	ApplyLogicEffectGroupId02        *string `json:"ApplyLogicEffectGroupId02"`
	MinApplyStackCount02             int32   `json:"MinApplyStackCount02"`
	DefaultDistributeRate02          int64   `json:"DefaultDistributeRate02"`
	AddDistributeRatePerStackCount02 int64   `json:"AddDistributeRatePerStackCount02"`
	ApplyLogicEffectGroupId03        *string `json:"ApplyLogicEffectGroupId03"`
	MinApplyStackCount03             int32   `json:"MinApplyStackCount03"`
	DefaultDistributeRate03          int64   `json:"DefaultDistributeRate03"`
	AddDistributeRatePerStackCount03 int64   `json:"AddDistributeRatePerStackCount03"`
	Duration                         int64   `json:"Duration"`
	Dispellable                      bool    `json:"Dispellable"`
}

func (*StackDamageEffectDAO) isLogicEffectDAO() {}

func (v StackDamageEffectDAO) MarshalJSON() ([]byte, error) {
	type alias StackDamageEffectDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "StackDamageEffectDAO",
		alias:              alias(v),
	})
}
