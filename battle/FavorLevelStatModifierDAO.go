package battle

import (
	"encoding/json"
)

type FavorLevelStatModifierDAO struct {
	SkillAbilityModifierDAOBase
	FavorCountMin int64       `json:"FavorCountMin"`
	FavorCountMax int64       `json:"FavorCountMax"`
	IncludeType   IncludeType `json:"IncludeType"`
}

func (*FavorLevelStatModifierDAO) isSkillAbilityModifierDAO() {}

func (v FavorLevelStatModifierDAO) MarshalJSON() ([]byte, error) {
	type alias FavorLevelStatModifierDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "FavorLevelStatModifierDAO",
		alias:              alias(v),
	})
}
