package battle

import (
	"encoding/json"

	"github.com/arisu-archive/arona-flatbuffers/go/flatdata"
)

type StatChangeEffectDAO struct {
	LogicEffectDAOBase
	StatType                      flatdata.StatType     `json:"StatType"`
	EndCondition                  flatdata.EndCondition `json:"EndCondition"`
	EndConditionArgumentFirst     *string               `json:"EndConditionArgumentFirst"`
	EndConditionArgumentSecond    *string               `json:"EndConditionArgumentSecond"`
	RemoveCondition               flatdata.EndCondition `json:"RemoveCondition"`
	RemoveConditionArgumentFirst  *string               `json:"RemoveConditionArgumentFirst"`
	RemoveConditionArgumentSecond *string               `json:"RemoveConditionArgumentSecond"`
	BaseAmount                    int64                 `json:"BaseAmount"`
	CasterCoefficientAmount       int64                 `json:"CasterCoefficientAmount"`
	CasterStatType                flatdata.StatType     `json:"CasterStatType"`
	TargetCoefficientAmount       int64                 `json:"TargetCoefficientAmount"`
	Dispellable                   bool                  `json:"Dispellable"`
	StackSameEffectApplied        bool                  `json:"StackSameEffectApplied"`
	StackSameEffectCount          int32                 `json:"StackSameEffectCount"`
	ExpireOldIfStackCountOver     bool                  `json:"ExpireOldIfStackCountOver"`
	ChangeRateByCost              *string               `json:"ChangeRateByCost"`
	OverrideSkillType             SkillType             `json:"OverrideSkillType"`
}

func (*StatChangeEffectDAO) isLogicEffectDAO() {}

func (v StatChangeEffectDAO) MarshalJSON() ([]byte, error) {
	type alias StatChangeEffectDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "StatChangeEffectDAO",
		alias:              alias(v),
	})
}
