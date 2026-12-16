package battle

import (
	"encoding/json"
)

type MaxHpCapGaugeModifierDAO struct {
	SkillAbilityModifierDAOBase
	Operator      ComparisonOperator `json:"Operator"`
	MaxHpCapGauge int64              `json:"MaxHpCapGauge"`
	IncludeType   IncludeType        `json:"IncludeType"`
}

func (*MaxHpCapGaugeModifierDAO) isSkillAbilityModifierDAO() {}

func (v MaxHpCapGaugeModifierDAO) MarshalJSON() ([]byte, error) {
	type alias MaxHpCapGaugeModifierDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "MaxHpCapGaugeModifierDAO",
		alias:              alias(v),
	})
}
