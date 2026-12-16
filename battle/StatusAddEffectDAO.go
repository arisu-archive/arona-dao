package battle

import (
	"encoding/json"
)

type StatusAddEffectDAO struct {
	LogicEffectDAOBase
	TargetStatus          HeroStatus `json:"TargetStatus"`
	Duration              int32      `json:"Duration"`
	Dispellable           bool       `json:"Dispellable"`
	IgnoreOppressionCheck bool       `json:"IgnoreOppressionCheck"`
}

func (*StatusAddEffectDAO) isLogicEffectDAO() {}

func (v StatusAddEffectDAO) MarshalJSON() ([]byte, error) {
	type alias StatusAddEffectDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "StatusAddEffectDAO",
		alias:              alias(v),
	})
}
