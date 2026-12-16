package battle

import (
	"encoding/json"
)

type TargetDistanceDamageModifierDAO struct {
	SkillAbilityModifierDAOBase
	MinDistance   int32 `json:"MinDistance"`
	MaxDistance   int32 `json:"MaxDistance"`
	MinMultiplier int64 `json:"MinMultiplier"`
	MaxMultiplier int64 `json:"MaxMultiplier"`
}

func (*TargetDistanceDamageModifierDAO) isSkillAbilityModifierDAO() {}

func (v TargetDistanceDamageModifierDAO) MarshalJSON() ([]byte, error) {
	type alias TargetDistanceDamageModifierDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "TargetDistanceDamageModifierDAO",
		alias:              alias(v),
	})
}
