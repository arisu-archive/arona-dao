package battle

import (
	"encoding/json"
)

type SummonGroupSpawnerDAO struct {
	SkillEntityDAOBase
	SummonGroups []*SummonGroupDAO `json:"SummonGroups"`
}

func (*SummonGroupSpawnerDAO) isSkillEntityDAO() {}

func (v SummonGroupSpawnerDAO) MarshalJSON() ([]byte, error) {
	type alias SummonGroupSpawnerDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "SummonGroupSpawnerDAO",
		alias:              alias(v),
	})
}
