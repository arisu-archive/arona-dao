package battle

import (
	"encoding/json"
)

type CoverStateDamageModifierDAO struct {
	SkillAbilityModifierDAOBase
	Multiplier int64      `json:"Multiplier"`
	CoverState CoverState `json:"CoverState"`
}

func (*CoverStateDamageModifierDAO) isSkillAbilityModifierDAO() {}

func (v CoverStateDamageModifierDAO) MarshalJSON() ([]byte, error) {
	type alias CoverStateDamageModifierDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "CoverStateDamageModifierDAO",
		alias:              alias(v),
	})
}
