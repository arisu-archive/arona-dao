package battle

import (
	"encoding/json"
)

type CountListModifierDAOBase struct {
	SkillAbilityModifierDAOBase
	CountMin    int32       `json:"CountMin"`
	CountMax    int32       `json:"CountMax"`
	IncludeType IncludeType `json:"IncludeType"`
}

type CountListModifierDAO struct {
	CountListModifierDAOBase
}

func (*CountListModifierDAO) isSkillAbilityModifierDAO() {}

func (v CountListModifierDAO) MarshalJSON() ([]byte, error) {
	type alias CountListModifierDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "CountListModifierDAO",
		alias:              alias(v),
	})
}
