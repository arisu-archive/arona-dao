package battle

import (
	"encoding/json"
)

type StatusConditionalModifierDAO struct {
	SkillAbilityModifierDAOBase
	StatusToCheck HeroStatus  `json:"StatusToCheck"`
	IncludeType   IncludeType `json:"IncludeType"`
}

func (*StatusConditionalModifierDAO) isSkillAbilityModifierDAO() {}

func (v StatusConditionalModifierDAO) MarshalJSON() ([]byte, error) {
	type alias StatusConditionalModifierDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "StatusConditionalModifierDAO",
		alias:              alias(v),
	})
}
