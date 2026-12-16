package battle

import (
	"encoding/json"

	"github.com/arisu-archive/arona-flatbuffers/go/flatdata"
)

type AmplifyDoTReducePeriodEffectDAO struct {
	LogicEffectDAOBase
	Duration                    int64                              `json:"Duration"`
	RemoveCondition             flatdata.AmplifyDoTRemoveCondition `json:"RemoveCondition"`
	RemoveConditionArgument     *string                            `json:"RemoveConditionArgument"`
	Dispellable                 bool                               `json:"Dispellable"`
	PeriodReduceRate            int64                              `json:"PeriodReduceRate"`
	TargetLogicEffectTemplateId *string                            `json:"TargetLogicEffectTemplateId"`
}

func (*AmplifyDoTReducePeriodEffectDAO) isLogicEffectDAO() {}

func (v AmplifyDoTReducePeriodEffectDAO) MarshalJSON() ([]byte, error) {
	type alias AmplifyDoTReducePeriodEffectDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "AmplifyDoTReducePeriodEffectDAO",
		alias:              alias(v),
	})
}
