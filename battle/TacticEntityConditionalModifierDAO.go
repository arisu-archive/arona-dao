package battle

import (
	"encoding/json"
)

type TacticEntityConditionalModifierDAO struct {
	SkillAbilityModifierDAOBase
	Constraint TacticEntityConstraint `json:"Constraint"`
}

func (*TacticEntityConditionalModifierDAO) isSkillAbilityModifierDAO() {}

func (v TacticEntityConditionalModifierDAO) MarshalJSON() ([]byte, error) {
	type alias TacticEntityConditionalModifierDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "TacticEntityConditionalModifierDAO",
		alias:              alias(v),
	})
}
