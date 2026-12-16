package battle

import (
	"encoding/json"
)

type ApplyReduceDamageByHitRateModifierDAO struct {
	SkillAbilityModifierDAOBase
}

func (*ApplyReduceDamageByHitRateModifierDAO) isSkillAbilityModifierDAO() {}

func (v ApplyReduceDamageByHitRateModifierDAO) MarshalJSON() ([]byte, error) {
	type alias ApplyReduceDamageByHitRateModifierDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "ApplyReduceDamageByHitRateModifierDAO",
		alias:              alias(v),
	})
}
