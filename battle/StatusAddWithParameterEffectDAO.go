package battle

import (
	"encoding/json"
)

type StatusAddWithParameterEffectDAO struct {
	LogicEffectDAOBase
	TargetStatus          HeroStatus `json:"TargetStatus"`
	Duration              int32      `json:"Duration"`
	Dispellable           bool       `json:"Dispellable"`
	Parameter             int64      `json:"Parameter"`
	IgnoreOppressionCheck bool       `json:"IgnoreOppressionCheck"`
}

func (*StatusAddWithParameterEffectDAO) isLogicEffectDAO() {}

func (v StatusAddWithParameterEffectDAO) MarshalJSON() ([]byte, error) {
	type alias StatusAddWithParameterEffectDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "StatusAddWithParameterEffectDAO",
		alias:              alias(v),
	})
}
