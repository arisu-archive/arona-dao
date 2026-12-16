package battle

import (
	"encoding/json"
)

type ExtraHitTargetProjectileEntityDAO struct {
	TargetProjectileEntityDAOBase
	ExtraHitCheckTargetSide       TargetSideId     `json:"ExtraHitCheckTargetSide"`
	ExtraHitCheckTargetEntityType TargetEntityType `json:"ExtraHitCheckTargetEntityType"`
	Piercing                      bool             `json:"Piercing"`
	MaxExtraHitCount              int32            `json:"MaxExtraHitCount"`
}

func (*ExtraHitTargetProjectileEntityDAO) isProjectileEntityDAO() {}

func (*ExtraHitTargetProjectileEntityDAO) isSkillEntityDAO() {}

func (v ExtraHitTargetProjectileEntityDAO) MarshalJSON() ([]byte, error) {
	type alias ExtraHitTargetProjectileEntityDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "ExtraHitTargetProjectileEntityDAO",
		alias:              alias(v),
	})
}
