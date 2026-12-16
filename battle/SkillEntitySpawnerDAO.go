package battle

import (
	"encoding/json"
)

type SkillEntitySpawnerDAO struct {
	SkillEntityDAOBase
	Duration                                 int32                            `json:"Duration"`
	SpawnRule                                EntitySpawnRule                  `json:"SpawnRule"`
	RemoveEntityIfSkillCancel                bool                             `json:"RemoveEntityIfSkillCancel"`
	OverrideSkillStartTimingWithSpawnerSpawn bool                             `json:"OverrideSkillStartTimingWithSpawnerSpawn"`
	DistributeType                           SkillToTargetDistributeType      `json:"DistributeType"`
	FireToNextTargetWhenEachToEach           bool                             `json:"FireToNextTargetWhenEachToEach"`
	EntityTimeline                           []*SkillEntitySpawnerTimelineDAO `json:"EntityTimeline"`
}

func (*SkillEntitySpawnerDAO) isSkillEntityDAO() {}

func (v SkillEntitySpawnerDAO) MarshalJSON() ([]byte, error) {
	type alias SkillEntitySpawnerDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "SkillEntitySpawnerDAO",
		alias:              alias(v),
	})
}
