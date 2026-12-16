package battle

import (
	"encoding/json"
)

type StatusAddWithStringParameterEffectDAO struct {
	LogicEffectDAOBase
	TargetStatus          HeroStatus `json:"TargetStatus"`
	Duration              int32      `json:"Duration"`
	Dispellable           bool       `json:"Dispellable"`
	Parameter             *string    `json:"Parameter"`
	ParameterSecond       *string    `json:"ParameterSecond"`
	IgnoreOppressionCheck bool       `json:"IgnoreOppressionCheck"`
}

func (*StatusAddWithStringParameterEffectDAO) isLogicEffectDAO() {}

func (v StatusAddWithStringParameterEffectDAO) MarshalJSON() ([]byte, error) {
	type alias StatusAddWithStringParameterEffectDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "StatusAddWithStringParameterEffectDAO",
		alias:              alias(v),
	})
}
