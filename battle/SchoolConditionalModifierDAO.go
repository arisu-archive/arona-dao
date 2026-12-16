package battle

import (
	"encoding/json"
)

type SchoolConditionalModifierDAO struct {
	SkillAbilityModifierDAOBase
	SchoolConstraint SchoolConstraint `json:"SchoolConstraint"`
	CountConstraint  CountConstraint  `json:"CountConstraint"`
}

func (*SchoolConditionalModifierDAO) isSkillAbilityModifierDAO() {}

func (v SchoolConditionalModifierDAO) MarshalJSON() ([]byte, error) {
	type alias SchoolConditionalModifierDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "SchoolConditionalModifierDAO",
		alias:              alias(v),
	})
}
