package battle

import (
	"encoding/json"
)

type FixedFrameNontargetDestructibleProjectileEntityDAO struct {
	FixedFrameNontargetProjectileEntityDAOBase
	CharacterEntityForStat *CharacterEntityDAO    `json:"CharacterEntityForStat"`
	DestroyedSpawnEntity   *SkillEntitySpawnerDAO `json:"DestroyedSpawnEntity"`
}

func (*FixedFrameNontargetDestructibleProjectileEntityDAO) isFixedFrameProjectileEntityDAO() {}

func (*FixedFrameNontargetDestructibleProjectileEntityDAO) isSkillEntityDAO() {}

func (v FixedFrameNontargetDestructibleProjectileEntityDAO) MarshalJSON() ([]byte, error) {
	type alias FixedFrameNontargetDestructibleProjectileEntityDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "FixedFrameNontargetDestructibleProjectileEntityDAO",
		alias:              alias(v),
	})
}
