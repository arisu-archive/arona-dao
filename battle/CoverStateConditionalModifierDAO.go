package battle

import (
	"encoding/json"
)

type CoverStateConditionalModifierDAO struct {
	SkillAbilityModifierDAOBase
	CoverState CoverState `json:"CoverState"`
}

func (*CoverStateConditionalModifierDAO) isSkillAbilityModifierDAO() {}

func (v CoverStateConditionalModifierDAO) MarshalJSON() ([]byte, error) {
	type alias CoverStateConditionalModifierDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "CoverStateConditionalModifierDAO",
		alias:              alias(v),
	})
}
