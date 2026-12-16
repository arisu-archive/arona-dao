package battle

import (
	"encoding/json"
)

type FormIndexCheckModifierDAO struct {
	SkillAbilityModifierDAOBase
	FormIndex   int32       `json:"FormIndex"`
	IncludeType IncludeType `json:"IncludeType"`
}

func (*FormIndexCheckModifierDAO) isSkillAbilityModifierDAO() {}

func (v FormIndexCheckModifierDAO) MarshalJSON() ([]byte, error) {
	type alias FormIndexCheckModifierDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "FormIndexCheckModifierDAO",
		alias:              alias(v),
	})
}
