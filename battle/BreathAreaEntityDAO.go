package battle

import (
	"encoding/json"
)

type BreathAreaEntityDAO struct {
	FanAreaEntityDAOBase
	BarrierTransferAbilities []SkillAbilityDAO       `json:"BarrierTransferAbilities"`
	ExcludeRadius            int64                   `json:"ExcludeRadius"`
	RemoveWhenHit            bool                    `json:"RemoveWhenHit"`
	EntityType               TargetEntityType        `json:"EntityType"`
	NumberOfTargetsRequired  int32                   `json:"NumberOfTargetsRequired"`
	ApplyAbilitiesToTargets  *LevelOneTimeAbilityDAO `json:"ApplyAbilitiesToTargets"`
	ParticleEffectName       *string                 `json:"ParticleEffectName"`
}

func (*BreathAreaEntityDAO) isAreaEntityDAO() {}

func (*BreathAreaEntityDAO) isSkillEntityDAO() {}

func (v BreathAreaEntityDAO) MarshalJSON() ([]byte, error) {
	type alias BreathAreaEntityDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "BreathAreaEntityDAO",
		alias:              alias(v),
	})
}
