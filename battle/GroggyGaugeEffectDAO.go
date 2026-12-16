package battle

import (
	"encoding/json"
)

type GroggyGaugeEffectDAO struct {
	LogicEffectDAOBase
	Amount                  int64 `json:"Amount"`
	TargetCoefficientAmount int64 `json:"TargetCoefficientAmount"`
	CasterCoefficientAmount int64 `json:"CasterCoefficientAmount"`
}

func (*GroggyGaugeEffectDAO) isLogicEffectDAO() {}

func (v GroggyGaugeEffectDAO) MarshalJSON() ([]byte, error) {
	type alias GroggyGaugeEffectDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "GroggyGaugeEffectDAO",
		alias:              alias(v),
	})
}
