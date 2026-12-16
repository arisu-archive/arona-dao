package battle

import (
	"encoding/json"
)

type CountListLogicEffectTypeModifierDAO struct {
	CountListModifierDAOBase
	LogicEffectTypeList []*string `json:"LogicEffectTypeList"`
}

func (*CountListLogicEffectTypeModifierDAO) isSkillAbilityModifierDAO() {}

func (v CountListLogicEffectTypeModifierDAO) MarshalJSON() ([]byte, error) {
	type alias CountListLogicEffectTypeModifierDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "CountListLogicEffectTypeModifierDAO",
		alias:              alias(v),
	})
}
