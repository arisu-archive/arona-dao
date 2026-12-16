package battle

import (
	"encoding/json"
)

type ChangeStatLogicApplicationGaugeEffectDAO struct {
	LogicEffectDAOBase
	SetGaugeEnergyToTargetHpRatio int64   `json:"SetGaugeEnergyToTargetHpRatio"`
	StartGaugeEnergyRatio         int64   `json:"StartGaugeEnergyRatio"`
	Dispellable                   bool    `json:"Dispellable"`
	LogicEffectTypeReduceGauge    *string `json:"LogicEffectTypeReduceGauge"`
	UIPath                        *string `json:"UIPath"`
	GaugeTraceElement             *string `json:"GaugeTraceElement"`
}

func (*ChangeStatLogicApplicationGaugeEffectDAO) isLogicEffectDAO() {}

func (v ChangeStatLogicApplicationGaugeEffectDAO) MarshalJSON() ([]byte, error) {
	type alias ChangeStatLogicApplicationGaugeEffectDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "ChangeStatLogicApplicationGaugeEffectDAO",
		alias:              alias(v),
	})
}
