package battle

import (
	"encoding/json"
)

type MaxHPCapGaugeValueEffectDAO struct {
	LogicEffectDAOBase
	MaxHPCapGaugeValue int32 `json:"MaxHPCapGaugeValue"`
}

func (*MaxHPCapGaugeValueEffectDAO) isLogicEffectDAO() {}

func (v MaxHPCapGaugeValueEffectDAO) MarshalJSON() ([]byte, error) {
	type alias MaxHPCapGaugeValueEffectDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "MaxHPCapGaugeValueEffectDAO",
		alias:              alias(v),
	})
}
