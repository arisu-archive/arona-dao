package battle

import (
	"encoding/json"
)

type ManualSkillDAO struct {
	SkillLogicDAOBase
	Abilities       []SkillAbilityDAO `json:"Abilities"`
	ManualSkillType ManualSkillTypes  `json:"ManualSkillType"`
}

func (*ManualSkillDAO) isSkillLogicDAO() {}

func (v ManualSkillDAO) MarshalJSON() ([]byte, error) {
	type alias ManualSkillDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "ManualSkillDAO",
		alias:              alias(v),
	})
}
