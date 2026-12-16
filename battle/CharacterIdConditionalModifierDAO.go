package battle

import (
	"encoding/json"
)

type CharacterIdConditionalModifierDAO struct {
	SkillAbilityModifierDAOBase
	CharacterIdList []int64      `json:"CharacterIdList"`
	TargetSide      TargetSideId `json:"TargetSide"`
	IncludeType     IncludeType  `json:"IncludeType"`
}

func (*CharacterIdConditionalModifierDAO) isSkillAbilityModifierDAO() {}

func (v CharacterIdConditionalModifierDAO) MarshalJSON() ([]byte, error) {
	type alias CharacterIdConditionalModifierDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "CharacterIdConditionalModifierDAO",
		alias:              alias(v),
	})
}
