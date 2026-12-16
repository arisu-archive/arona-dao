package battle

import (
	"encoding/json"
)

type AddSkillCostEffectDAO struct {
	LogicEffectDAOBase
	Amount int64 `json:"Amount"`
}

func (*AddSkillCostEffectDAO) isLogicEffectDAO() {}

func (v AddSkillCostEffectDAO) MarshalJSON() ([]byte, error) {
	type alias AddSkillCostEffectDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "AddSkillCostEffectDAO",
		alias:              alias(v),
	})
}
