package battle

import (
	"encoding/json"

	"github.com/arisu-archive/arona-flatbuffers/go/flatdata"
)

type HealedLimitEffectDAO struct {
	LogicEffectDAOBase
	LimitAmount                int64                 `json:"LimitAmount"`
	LimitHPRate                int64                 `json:"LimitHPRate"`
	ExtraStatType              ExtraStatType         `json:"ExtraStatType"`
	EndCondition               flatdata.EndCondition `json:"EndCondition"`
	EndConditionArgumentFirst  *string               `json:"EndConditionArgumentFirst"`
	EndConditionArgumentSecond *string               `json:"EndConditionArgumentSecond"`
	Dispellable                bool                  `json:"Dispellable"`
}

func (*HealedLimitEffectDAO) isLogicEffectDAO() {}

func (v HealedLimitEffectDAO) MarshalJSON() ([]byte, error) {
	type alias HealedLimitEffectDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "HealedLimitEffectDAO",
		alias:              alias(v),
	})
}
