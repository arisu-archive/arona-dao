package battle

import (
	"encoding/json"
)

type LevelOneTimeAbilityDAO struct {
	SkillAbilityDAOBase
}

func (*LevelOneTimeAbilityDAO) isSkillAbilityDAO() {}

func (v LevelOneTimeAbilityDAO) MarshalJSON() ([]byte, error) {
	type alias LevelOneTimeAbilityDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "LevelOneTimeAbilityDAO",
		alias:              alias(v),
	})
}
