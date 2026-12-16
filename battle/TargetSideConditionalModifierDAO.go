package battle

import (
	"encoding/json"
)

type TargetSideConditionalModifierDAO struct {
	SkillAbilityModifierDAOBase
	TargetSide  TargetSideId `json:"TargetSide"`
	IncludeType IncludeType  `json:"IncludeType"`
}

func (*TargetSideConditionalModifierDAO) isSkillAbilityModifierDAO() {}

func (v TargetSideConditionalModifierDAO) MarshalJSON() ([]byte, error) {
	type alias TargetSideConditionalModifierDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "TargetSideConditionalModifierDAO",
		alias:              alias(v),
	})
}
