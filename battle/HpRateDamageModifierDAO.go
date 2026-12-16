package battle

import (
	"encoding/json"
)

type HpRateDamageModifierDAO struct {
	SkillAbilityModifierDAOBase
	MinHpRate           int64 `json:"MinHpRate"`
	MaxHpRate           int64 `json:"MaxHpRate"`
	MinDamageMultiplier int64 `json:"MinDamageMultiplier"`
	MaxDamageMultiplier int64 `json:"MaxDamageMultiplier"`
}

func (*HpRateDamageModifierDAO) isSkillAbilityModifierDAO() {}

func (v HpRateDamageModifierDAO) MarshalJSON() ([]byte, error) {
	type alias HpRateDamageModifierDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "HpRateDamageModifierDAO",
		alias:              alias(v),
	})
}
