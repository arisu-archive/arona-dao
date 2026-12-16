package battle

import (
	"encoding/json"
)

type ChangeCurrentHpRateEffectDAO struct {
	LogicEffectDAOBase
	HpRateChange int64 `json:"HpRateChange"`
}

func (*ChangeCurrentHpRateEffectDAO) isLogicEffectDAO() {}

func (v ChangeCurrentHpRateEffectDAO) MarshalJSON() ([]byte, error) {
	type alias ChangeCurrentHpRateEffectDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "ChangeCurrentHpRateEffectDAO",
		alias:              alias(v),
	})
}
