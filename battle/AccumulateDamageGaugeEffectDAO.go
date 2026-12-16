package battle

import (
	"encoding/json"
)

type AccumulateDamageGaugeEffectDAO struct {
	LogicEffectDAOBase
	Duration                        int32   `json:"Duration"`
	MaxGaugeValue                   int64   `json:"MaxGaugeValue"`
	IgnoreLogicEffectTemplateIdList *string `json:"IgnoreLogicEffectTemplateIdList"`
	MaxGaugeLogicEffectGroupIdList  *string `json:"MaxGaugeLogicEffectGroupIdList"`
	GaugeReduceValuePerSecond       int64   `json:"GaugeReduceValuePerSecond"`
	GaugeReduceStartDelay           int64   `json:"GaugeReduceStartDelay"`
	GaugeFillCap                    int64   `json:"GaugeFillCap"`
	Dispellable                     bool    `json:"Dispellable"`
}

func (*AccumulateDamageGaugeEffectDAO) isLogicEffectDAO() {}

func (v AccumulateDamageGaugeEffectDAO) MarshalJSON() ([]byte, error) {
	type alias AccumulateDamageGaugeEffectDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "AccumulateDamageGaugeEffectDAO",
		alias:              alias(v),
	})
}
