package battle

import (
	"encoding/json"
)

type FixedFrameTargetProjectileEntityDAOBase struct {
	FixedFrameProjectileEntityDAOBase
}

type FixedFrameTargetProjectileEntityDAO struct {
	FixedFrameTargetProjectileEntityDAOBase
}

func (*FixedFrameTargetProjectileEntityDAO) isFixedFrameProjectileEntityDAO() {}

func (*FixedFrameTargetProjectileEntityDAO) isSkillEntityDAO() {}

func (v FixedFrameTargetProjectileEntityDAO) MarshalJSON() ([]byte, error) {
	type alias FixedFrameTargetProjectileEntityDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "FixedFrameTargetProjectileEntityDAO",
		alias:              alias(v),
	})
}
