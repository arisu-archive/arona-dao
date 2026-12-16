package battle

import (
	"encoding/json"
)

type SupporterEntityDAO struct {
	SummonEntityDAOBase
	CostumeId                           int64             `json:"CostumeId"`
	InitialAbilities                    []SkillAbilityDAO `json:"InitialAbilities"`
	SuccessionFromCasterEquip           bool              `json:"SuccessionFromCasterEquip"`
	SuccessionFromCasterCharacterWeapon bool              `json:"SuccessionFromCasterCharacterWeapon"`
	SuccessionFromCasterCharacterGear   bool              `json:"SuccessionFromCasterCharacterGear"`
}

func (*SupporterEntityDAO) isSkillEntityDAO() {}

func (*SupporterEntityDAO) isSummonEntityDAO() {}

func (v SupporterEntityDAO) MarshalJSON() ([]byte, error) {
	type alias SupporterEntityDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "SupporterEntityDAO",
		alias:              alias(v),
	})
}
