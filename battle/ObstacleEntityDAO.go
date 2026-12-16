package battle

import (
	"encoding/json"
)

type ObstacleEntityDAO struct {
	SummonEntityDAOBase
	InitialAbilities              []SkillAbilityDAO      `json:"InitialAbilities"`
	InitialSkillEntitySpawnerData *SkillEntitySpawnerDAO `json:"InitialSkillEntitySpawnerData"`
}

func (*ObstacleEntityDAO) isSkillEntityDAO() {}

func (*ObstacleEntityDAO) isSummonEntityDAO() {}

func (v ObstacleEntityDAO) MarshalJSON() ([]byte, error) {
	type alias ObstacleEntityDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "ObstacleEntityDAO",
		alias:              alias(v),
	})
}
