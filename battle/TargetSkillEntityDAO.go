package battle

import (
	"encoding/json"
)

type TargetSkillEntityDAOBase struct {
	SkillEntityDAOBase
	Abilities []SkillAbilityDAO `json:"Abilities"`
}

type TargetSkillEntityDAO struct {
	TargetSkillEntityDAOBase
}

func (*TargetSkillEntityDAO) isSkillEntityDAO() {}

func (v TargetSkillEntityDAO) MarshalJSON() ([]byte, error) {
	type alias TargetSkillEntityDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "TargetSkillEntityDAO",
		alias:              alias(v),
	})
}
