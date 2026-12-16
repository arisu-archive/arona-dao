package battle

import (
	"encoding/json"

	"github.com/arisu-archive/arona-flatbuffers/go/flatdata"
)

type AccumulateEffectDAO struct {
	LogicEffectDAOBase
	AccumulateType                   AccumulateCheckType        `json:"AccumulateType"`
	AccumulateRate                   int64                      `json:"AccumulateRate"`
	AccumulateCasterTargetSideFilter TargetSideId               `json:"AccumulateCasterTargetSideFilter"`
	LimitSourceStat                  flatdata.StatType          `json:"LimitSourceStat"`
	LimitSourceStatRate              int64                      `json:"LimitSourceStatRate"`
	LimitAmount                      int64                      `json:"LimitAmount"`
	ExecuteConditionType             AccumulateExecuteCondition `json:"ExecuteConditionType"`
	ExecuteConditionAmount           int64                      `json:"ExecuteConditionAmount"`
	Duration                         int64                      `json:"Duration"`
	ExecuteAccumulateLogicEffectOnly *string                    `json:"ExecuteAccumulateLogicEffectOnly"`
	ExecuteLogicEffectGroupId01      *string                    `json:"ExecuteLogicEffectGroupId01"`
	ExecuteLogicEffectGroupId02      *string                    `json:"ExecuteLogicEffectGroupId02"`
	ExecuteLogicEffectGroupId03      *string                    `json:"ExecuteLogicEffectGroupId03"`
	ExecuteLogicEffectGroupId04      *string                    `json:"ExecuteLogicEffectGroupId04"`
}

func (*AccumulateEffectDAO) isLogicEffectDAO() {}

func (v AccumulateEffectDAO) MarshalJSON() ([]byte, error) {
	type alias AccumulateEffectDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "AccumulateEffectDAO",
		alias:              alias(v),
	})
}
