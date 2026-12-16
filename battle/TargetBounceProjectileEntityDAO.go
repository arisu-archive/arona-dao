package battle

import (
	"encoding/json"
)

type TargetBounceProjectileEntityDAO struct {
	TargetProjectileEntityDAOBase
	BounceRadius                   int64                            `json:"BounceRadius"`
	AllowBounceTargetDuplication   bool                             `json:"AllowBounceTargetDuplication"`
	BounceCheckTiming              BounceConditionCheckTiming       `json:"BounceCheckTiming"`
	BounceConditionCheckFixedDelay int32                            `json:"BounceConditionCheckFixedDelay"`
	BounceCondition                NontargetBounceCondition         `json:"BounceCondition"`
	BounceProjectileEntity         *TargetBounceProjectileEntityDAO `json:"BounceProjectileEntity"`
}

func (*TargetBounceProjectileEntityDAO) isProjectileEntityDAO() {}

func (*TargetBounceProjectileEntityDAO) isSkillEntityDAO() {}

func (v TargetBounceProjectileEntityDAO) MarshalJSON() ([]byte, error) {
	type alias TargetBounceProjectileEntityDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "TargetBounceProjectileEntityDAO",
		alias:              alias(v),
	})
}
