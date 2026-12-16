package battle

import (
	"encoding/json"

	"github.com/arisu-archive/arona-flatbuffers/go/flatdata"
)

type AmplifyDoTAdditionalTickEffectDAO struct {
	LogicEffectDAOBase
	Duration                       int64                              `json:"Duration"`
	RemoveCondition                flatdata.AmplifyDoTRemoveCondition `json:"RemoveCondition"`
	RemoveConditionArgument        *string                            `json:"RemoveConditionArgument"`
	Dispellable                    bool                               `json:"Dispellable"`
	TargetLogicEffectTemplateId    *string                            `json:"TargetLogicEffectTemplateId"`
	AdditionalTickDamageApplyCount int32                              `json:"AdditionalTickDamageApplyCount"`
	AdditionalTickDamageRate       int64                              `json:"AdditionalTickDamageRate"`
	AdditionalTickInterval         int32                              `json:"AdditionalTickInterval"`
}

func (*AmplifyDoTAdditionalTickEffectDAO) isLogicEffectDAO() {}

func (v AmplifyDoTAdditionalTickEffectDAO) MarshalJSON() ([]byte, error) {
	type alias AmplifyDoTAdditionalTickEffectDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "AmplifyDoTAdditionalTickEffectDAO",
		alias:              alias(v),
	})
}
