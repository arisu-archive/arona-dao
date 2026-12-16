package battle

import (
	"encoding/json"
)

type LogicEffectTemplateModifierDAO struct {
	SkillAbilityModifierDAOBase
	TemplateId  *string     `json:"TemplateId"`
	IncludeType IncludeType `json:"IncludeType"`
}

func (*LogicEffectTemplateModifierDAO) isSkillAbilityModifierDAO() {}

func (v LogicEffectTemplateModifierDAO) MarshalJSON() ([]byte, error) {
	type alias LogicEffectTemplateModifierDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "LogicEffectTemplateModifierDAO",
		alias:              alias(v),
	})
}
