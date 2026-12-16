package battle

import (
	"encoding/json"
)

type CountListLogicEffectTemplateModifierDAO struct {
	CountListModifierDAOBase
	TemplateIdList     []*string `json:"TemplateIdList"`
	CountTrueCondition bool      `json:"CountTrueCondition"`
}

func (*CountListLogicEffectTemplateModifierDAO) isSkillAbilityModifierDAO() {}

func (v CountListLogicEffectTemplateModifierDAO) MarshalJSON() ([]byte, error) {
	type alias CountListLogicEffectTemplateModifierDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "CountListLogicEffectTemplateModifierDAO",
		alias:              alias(v),
	})
}
