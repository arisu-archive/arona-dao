package battle

import (
	"encoding/json"
)

type HpRateModifierDAO struct {
	SkillAbilityModifierDAOBase
	Operator    ComparisonOperator `json:"Operator"`
	HpRate      int64              `json:"HpRate"`
	IncludeType IncludeType        `json:"IncludeType"`
}

func (*HpRateModifierDAO) isSkillAbilityModifierDAO() {}

func (v HpRateModifierDAO) MarshalJSON() ([]byte, error) {
	type alias HpRateModifierDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "HpRateModifierDAO",
		alias:              alias(v),
	})
}
