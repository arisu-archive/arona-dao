package battle

import (
	"encoding/json"
)

type NontargetProjectileEntityDAOBase struct {
	ProjectileEntityDAOBase
	BarrierTransferAbilities       []SkillAbilityDAO          `json:"BarrierTransferAbilities"`
	AngleOffset                    float32                    `json:"AngleOffset"`
	ExpireDistance                 int64                      `json:"ExpireDistance"`
	Piercing                       bool                       `json:"Piercing"`
	MaxPiercingCount               int32                      `json:"MaxPiercingCount"`
	BounceCheckTiming              BounceConditionCheckTiming `json:"BounceCheckTiming"`
	BounceConditionCheckFixedDelay int32                      `json:"BounceConditionCheckFixedDelay"`
	BounceCondition                NontargetBounceCondition   `json:"BounceCondition"`
	BounceEntity                   SkillEntityDAO             `json:"BounceEntity"`
}

type NontargetProjectileEntityDAO struct {
	NontargetProjectileEntityDAOBase
}

func (*NontargetProjectileEntityDAO) isProjectileEntityDAO() {}

func (*NontargetProjectileEntityDAO) isSkillEntityDAO() {}

func (v NontargetProjectileEntityDAO) MarshalJSON() ([]byte, error) {
	type alias NontargetProjectileEntityDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "NontargetProjectileEntityDAO",
		alias:              alias(v),
	})
}
