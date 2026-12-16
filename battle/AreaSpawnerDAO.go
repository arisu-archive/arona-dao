package battle

import (
	"encoding/json"
)

type AreaSpawnerDAO struct {
	SkillEntityDAOBase
	Duration       int32              `json:"Duration"`
	EntityTimeline []*AreaTimelineDAO `json:"EntityTimeline"`
}

func (*AreaSpawnerDAO) isSkillEntityDAO() {}

func (v AreaSpawnerDAO) MarshalJSON() ([]byte, error) {
	type alias AreaSpawnerDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "AreaSpawnerDAO",
		alias:              alias(v),
	})
}
