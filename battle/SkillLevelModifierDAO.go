package battle

import (
	"encoding/json"
)

type SkillLevelModifierDAO struct {
	SkillAbilityModifierDAOBase
	SkillSlot   SkillSlot          `json:"SkillSlot"`
	Operator    ComparisonOperator `json:"Operator"`
	SkillLevel  int32              `json:"SkillLevel"`
	IncludeType IncludeType        `json:"IncludeType"`
}

func (*SkillLevelModifierDAO) isSkillAbilityModifierDAO() {}

func (v SkillLevelModifierDAO) MarshalJSON() ([]byte, error) {
	type alias SkillLevelModifierDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "SkillLevelModifierDAO",
		alias:              alias(v),
	})
}
