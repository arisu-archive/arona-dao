package battle

import (
	"encoding/json"

	"github.com/arisu-archive/arona-flatbuffers/go/flatdata"
)

type LogicEffectCategoryModifierDAO struct {
	SkillAbilityModifierDAOBase
	LogicEffectCategory flatdata.LogicEffectCategory `json:"LogicEffectCategory"`
	IncludeType         IncludeType                  `json:"IncludeType"`
}

func (*LogicEffectCategoryModifierDAO) isSkillAbilityModifierDAO() {}

func (v LogicEffectCategoryModifierDAO) MarshalJSON() ([]byte, error) {
	type alias LogicEffectCategoryModifierDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "LogicEffectCategoryModifierDAO",
		alias:              alias(v),
	})
}
