package battle

import (
	"encoding/json"
)

type NontargetDestructibleOnRailsProjectileEntityDAO struct {
	NontargetDestructibleProjectileEntityDAOBase
	UseMovePoints          bool      `json:"UseMovePoints"`
	MovePointCommandIdList []*string `json:"MovePointCommandIdList"`
	RepeatMove             bool      `json:"RepeatMove"`
	AllowDuplicateHit      bool      `json:"AllowDuplicateHit"`
}

func (*NontargetDestructibleOnRailsProjectileEntityDAO) isProjectileEntityDAO() {}

func (*NontargetDestructibleOnRailsProjectileEntityDAO) isSkillEntityDAO() {}

func (v NontargetDestructibleOnRailsProjectileEntityDAO) MarshalJSON() ([]byte, error) {
	type alias NontargetDestructibleOnRailsProjectileEntityDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "NontargetDestructibleOnRailsProjectileEntityDAO",
		alias:              alias(v),
	})
}
