package battle

import (
	"encoding/json"
)

type SetTargetHpEffectDAO struct {
	LogicEffectDAOBase
	Amount          int64         `json:"Amount"`
	ExtraStatSource ExtraStatType `json:"ExtraStatSource"`
	ExtraStatRate   int64         `json:"ExtraStatRate"`
}

func (*SetTargetHpEffectDAO) isLogicEffectDAO() {}

func (v SetTargetHpEffectDAO) MarshalJSON() ([]byte, error) {
	type alias SetTargetHpEffectDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "SetTargetHpEffectDAO",
		alias:              alias(v),
	})
}
