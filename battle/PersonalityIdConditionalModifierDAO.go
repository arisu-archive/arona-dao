package battle

import (
	"encoding/json"
)

type PersonalityIdConditionalModifierDAO struct {
	SkillAbilityModifierDAOBase
	PersonalityIdList []int64     `json:"PersonalityIdList"`
	IncludeType       IncludeType `json:"IncludeType"`
}

func (*PersonalityIdConditionalModifierDAO) isSkillAbilityModifierDAO() {}

func (v PersonalityIdConditionalModifierDAO) MarshalJSON() ([]byte, error) {
	type alias PersonalityIdConditionalModifierDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "PersonalityIdConditionalModifierDAO",
		alias:              alias(v),
	})
}
