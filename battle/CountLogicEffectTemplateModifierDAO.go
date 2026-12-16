package battle

import (
	"encoding/json"
)

type CountLogicEffectTemplateModifierDAO struct {
	SkillAbilityModifierDAOBase
	TemplateId  *string     `json:"TemplateId"`
	CountMin    int32       `json:"CountMin"`
	CountMax    int32       `json:"CountMax"`
	IncludeType IncludeType `json:"IncludeType"`
}

func (*CountLogicEffectTemplateModifierDAO) isSkillAbilityModifierDAO() {}

func (v CountLogicEffectTemplateModifierDAO) MarshalJSON() ([]byte, error) {
	type alias CountLogicEffectTemplateModifierDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "CountLogicEffectTemplateModifierDAO",
		alias:              alias(v),
	})
}
