package battle

import (
	"encoding/json"
)

type CrowdControlGaugeEffectDAO struct {
	LogicEffectDAOBase
	ApplyCrowdControlType           CrowdControlGaugeApplyType `json:"ApplyCrowdControlType"`
	Duration                        int32                      `json:"Duration"`
	MaxGaugeValue                   int32                      `json:"MaxGaugeValue"`
	IgnoreLogicEffectTemplateIdList *string                    `json:"IgnoreLogicEffectTemplateIdList"`
	MaxGaugeLogicEffectGroupIdList  *string                    `json:"MaxGaugeLogicEffectGroupIdList"`
	GaugeReduceValuePerSecond       int64                      `json:"GaugeReduceValuePerSecond"`
	GaugeReduceStartDelay           int64                      `json:"GaugeReduceStartDelay"`
	GaugeFillCap                    int32                      `json:"GaugeFillCap"`
	IsCalculateOppression           bool                       `json:"IsCalculateOppression"`
	Dispellable                     bool                       `json:"Dispellable"`
}

func (*CrowdControlGaugeEffectDAO) isLogicEffectDAO() {}

func (v CrowdControlGaugeEffectDAO) MarshalJSON() ([]byte, error) {
	type alias CrowdControlGaugeEffectDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "CrowdControlGaugeEffectDAO",
		alias:              alias(v),
	})
}
