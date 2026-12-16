package battle

import (
	"encoding/json"
)

type CostRegenBanEffectDAO struct {
	LogicEffectDAOBase
	Duration    int64 `json:"Duration"`
	Dispellable bool  `json:"Dispellable"`
}

func (*CostRegenBanEffectDAO) isLogicEffectDAO() {}

func (v CostRegenBanEffectDAO) MarshalJSON() ([]byte, error) {
	type alias CostRegenBanEffectDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "CostRegenBanEffectDAO",
		alias:              alias(v),
	})
}
