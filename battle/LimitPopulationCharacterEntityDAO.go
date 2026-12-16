package battle

import (
	"encoding/json"
)

type LimitPopulationCharacterEntityDAO struct {
	CharacterEntityDAOBase
	LimitPopulation   int32             `json:"LimitPopulation"`
	PopulationGroupId *string           `json:"PopulationGroupId"`
	OverLimitRule     OverLimitBehavior `json:"OverLimitRule"`
	OverLimitAbility  []SkillAbilityDAO `json:"OverLimitAbility"`
	OverLimitTarget   TargetSortRule    `json:"OverLimitTarget"`
}

func (*LimitPopulationCharacterEntityDAO) isSkillEntityDAO() {}

func (*LimitPopulationCharacterEntityDAO) isSummonEntityDAO() {}

func (v LimitPopulationCharacterEntityDAO) MarshalJSON() ([]byte, error) {
	type alias LimitPopulationCharacterEntityDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "LimitPopulationCharacterEntityDAO",
		alias:              alias(v),
	})
}
