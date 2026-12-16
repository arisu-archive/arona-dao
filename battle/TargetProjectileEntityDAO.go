package battle

import (
	"encoding/json"
)

type TargetProjectileEntityDAOBase struct {
	ProjectileEntityDAOBase
}

type TargetProjectileEntityDAO struct {
	TargetProjectileEntityDAOBase
}

func (*TargetProjectileEntityDAO) isProjectileEntityDAO() {}

func (*TargetProjectileEntityDAO) isSkillEntityDAO() {}

func (v TargetProjectileEntityDAO) MarshalJSON() ([]byte, error) {
	type alias TargetProjectileEntityDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "TargetProjectileEntityDAO",
		alias:              alias(v),
	})
}
