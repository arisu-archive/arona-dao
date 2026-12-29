package stage

import (
	"encoding/json"
)

type SkillUsePoint struct {
	SpawnPointBaseBase
}

func (*SkillUsePoint) isSpawnPointBase() {}

func (v SkillUsePoint) MarshalJSON() ([]byte, error) {
	type alias SkillUsePoint
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "SkillUsePoint",
		alias:              alias(v),
	})
}
