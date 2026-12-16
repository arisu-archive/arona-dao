package battle

import (
	"encoding/json"
)

type CountLogicEffectTypeModifierDAO struct {
	SkillAbilityModifierDAOBase
	LogicEffectType *string     `json:"LogicEffectType"`
	CountMin        int32       `json:"CountMin"`
	CountMax        int32       `json:"CountMax"`
	IncludeType     IncludeType `json:"IncludeType"`
}

func (*CountLogicEffectTypeModifierDAO) isSkillAbilityModifierDAO() {}

func (v CountLogicEffectTypeModifierDAO) MarshalJSON() ([]byte, error) {
	type alias CountLogicEffectTypeModifierDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "CountLogicEffectTypeModifierDAO",
		alias:              alias(v),
	})
}
