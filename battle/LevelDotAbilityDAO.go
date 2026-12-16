package battle

import (
	"encoding/json"
)

type LevelDotAbilityDAO struct {
	SkillAbilityDAOBase
	TotalCount int32 `json:"TotalCount"`
	Interval   int32 `json:"Interval"`
}

func (*LevelDotAbilityDAO) isSkillAbilityDAO() {}

func (v LevelDotAbilityDAO) MarshalJSON() ([]byte, error) {
	type alias LevelDotAbilityDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "LevelDotAbilityDAO",
		alias:              alias(v),
	})
}
