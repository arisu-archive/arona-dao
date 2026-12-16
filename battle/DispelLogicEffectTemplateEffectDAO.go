package battle

import (
	"encoding/json"
)

type DispelLogicEffectTemplateEffectDAO struct {
	LogicEffectDAOBase
	LogicEffectTemplateToDispel *string `json:"LogicEffectTemplateToDispel"`
	DispelCount                 int32   `json:"DispelCount"`
}

func (*DispelLogicEffectTemplateEffectDAO) isLogicEffectDAO() {}

func (v DispelLogicEffectTemplateEffectDAO) MarshalJSON() ([]byte, error) {
	type alias DispelLogicEffectTemplateEffectDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "DispelLogicEffectTemplateEffectDAO",
		alias:              alias(v),
	})
}
