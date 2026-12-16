package battle

import (
	"encoding/json"
)

type NontargetDestructibleProjectileEntityDAOBase struct {
	NontargetProjectileEntityDAOBase
	CharacterEntityForStat *CharacterEntityDAO    `json:"CharacterEntityForStat"`
	DestroyedSpawnEntity   *SkillEntitySpawnerDAO `json:"DestroyedSpawnEntity"`
}

type NontargetDestructibleProjectileEntityDAO struct {
	NontargetDestructibleProjectileEntityDAOBase
}

func (*NontargetDestructibleProjectileEntityDAO) isProjectileEntityDAO() {}

func (*NontargetDestructibleProjectileEntityDAO) isSkillEntityDAO() {}

func (v NontargetDestructibleProjectileEntityDAO) MarshalJSON() ([]byte, error) {
	type alias NontargetDestructibleProjectileEntityDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "NontargetDestructibleProjectileEntityDAO",
		alias:              alias(v),
	})
}
