package battle

import (
	"encoding/json"
)

type TargetAttachedEntityDAO struct {
	SkillEntityDAOBase
	Abilities []SkillAbilityDAO `json:"Abilities"`
}

func (*TargetAttachedEntityDAO) isSkillEntityDAO() {}

func (v TargetAttachedEntityDAO) MarshalJSON() ([]byte, error) {
	type alias TargetAttachedEntityDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "TargetAttachedEntityDAO",
		alias:              alias(v),
	})
}
