package battle

import (
	"encoding/json"
)

type FixedFrameExtraHitTargetProjectileEntityDAO struct {
	FixedFrameTargetProjectileEntityDAOBase
	ExtraHitCheckTargetSide       TargetSideId     `json:"ExtraHitCheckTargetSide"`
	ExtraHitCheckTargetEntityType TargetEntityType `json:"ExtraHitCheckTargetEntityType"`
	Piercing                      bool             `json:"Piercing"`
	MaxExtraHitCount              int32            `json:"MaxExtraHitCount"`
}

func (*FixedFrameExtraHitTargetProjectileEntityDAO) isFixedFrameProjectileEntityDAO() {}

func (*FixedFrameExtraHitTargetProjectileEntityDAO) isSkillEntityDAO() {}

func (v FixedFrameExtraHitTargetProjectileEntityDAO) MarshalJSON() ([]byte, error) {
	type alias FixedFrameExtraHitTargetProjectileEntityDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "FixedFrameExtraHitTargetProjectileEntityDAO",
		alias:              alias(v),
	})
}
