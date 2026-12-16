package battle

import (
	"encoding/json"
)

type FixedFrameTargetBounceProjectileEntityDAO struct {
	FixedFrameTargetProjectileEntityDAOBase
	BounceRadius                   int64                            `json:"BounceRadius"`
	AllowBounceTargetDuplication   bool                             `json:"AllowBounceTargetDuplication"`
	BounceCheckTiming              BounceConditionCheckTiming       `json:"BounceCheckTiming"`
	BounceConditionCheckFixedDelay int32                            `json:"BounceConditionCheckFixedDelay"`
	BounceCondition                NontargetBounceCondition         `json:"BounceCondition"`
	BounceProjectileEntity         *TargetBounceProjectileEntityDAO `json:"BounceProjectileEntity"`
}

func (*FixedFrameTargetBounceProjectileEntityDAO) isFixedFrameProjectileEntityDAO() {}

func (*FixedFrameTargetBounceProjectileEntityDAO) isSkillEntityDAO() {}

func (v FixedFrameTargetBounceProjectileEntityDAO) MarshalJSON() ([]byte, error) {
	type alias FixedFrameTargetBounceProjectileEntityDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "FixedFrameTargetBounceProjectileEntityDAO",
		alias:              alias(v),
	})
}
