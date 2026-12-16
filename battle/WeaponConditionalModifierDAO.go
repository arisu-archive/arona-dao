package battle

import (
	"encoding/json"
)

type WeaponConditionalModifierDAO struct {
	SkillAbilityModifierDAOBase
	WeaponConstraint WeaponConstraint `json:"WeaponConstraint"`
}

func (*WeaponConditionalModifierDAO) isSkillAbilityModifierDAO() {}

func (v WeaponConditionalModifierDAO) MarshalJSON() ([]byte, error) {
	type alias WeaponConditionalModifierDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "WeaponConditionalModifierDAO",
		alias:              alias(v),
	})
}
