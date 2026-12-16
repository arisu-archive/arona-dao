package battle

import (
	"encoding/json"
)

type CountListLogicEffectGroupIdModifierDAO struct {
	CountListModifierDAOBase
	LogicEffectGroupIdList []*string `json:"LogicEffectGroupIdList"`
}

func (*CountListLogicEffectGroupIdModifierDAO) isSkillAbilityModifierDAO() {}

func (v CountListLogicEffectGroupIdModifierDAO) MarshalJSON() ([]byte, error) {
	type alias CountListLogicEffectGroupIdModifierDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "CountListLogicEffectGroupIdModifierDAO",
		alias:              alias(v),
	})
}
