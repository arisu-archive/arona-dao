package battle

import (
	"encoding/json"

	"github.com/arisu-archive/arona-flatbuffers/go/flatdata"
)

type StatChangeByFavorRankEffectDAO struct {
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
	RatePerFavorRank              int64                 `json:"RatePerFavorRank"`
}

func (*StatChangeByFavorRankEffectDAO) isLogicEffectDAO() {}

func (v StatChangeByFavorRankEffectDAO) MarshalJSON() ([]byte, error) {
	type alias StatChangeByFavorRankEffectDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "StatChangeByFavorRankEffectDAO",
		alias:              alias(v),
	})
}
