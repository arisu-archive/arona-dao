package battle

import (
	"encoding/json"

	"github.com/arisu-archive/arona-flatbuffers/go/flatdata"
)

type CountListLogicEffectCategoryModifierDAO struct {
	CountListModifierDAOBase
	LogicEffectCategoryList []flatdata.LogicEffectCategory `json:"LogicEffectCategoryList"`
}

func (*CountListLogicEffectCategoryModifierDAO) isSkillAbilityModifierDAO() {}

func (v CountListLogicEffectCategoryModifierDAO) MarshalJSON() ([]byte, error) {
	type alias CountListLogicEffectCategoryModifierDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "CountListLogicEffectCategoryModifierDAO",
		alias:              alias(v),
	})
}
