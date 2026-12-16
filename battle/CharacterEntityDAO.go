package battle

import (
	"encoding/json"
)

type CharacterEntityDAOBase struct {
	SummonEntityDAOBase
	CostumeId                           int64                             `json:"CostumeId"`
	InitialAbilities                    []SkillAbilityDAO                 `json:"InitialAbilities"`
	SuccessionFromCasterEquip           bool                              `json:"SuccessionFromCasterEquip"`
	SuccessionFromCasterCharacterWeapon bool                              `json:"SuccessionFromCasterCharacterWeapon"`
	SuccessionFromCasterCharacterGear   bool                              `json:"SuccessionFromCasterCharacterGear"`
	InvisibleToStrikerPathing           bool                              `json:"InvisibleToStrikerPathing"`
	UseLinkedSummons                    bool                              `json:"UseLinkedSummons"`
	UseLinkedFormation                  bool                              `json:"UseLinkedFormation"`
	LinkedFormationOffset               []Vector2                         `json:"LinkedFormationOffset"`
	IsUseRetreat                        bool                              `json:"IsUseRetreat"`
	RetreatLogicId                      *RetreatAppliedLogicEffectGroupid `json:"RetreatLogicId"`
}

type CharacterEntityDAO struct {
	CharacterEntityDAOBase
}

func (*CharacterEntityDAO) isSkillEntityDAO() {}

func (*CharacterEntityDAO) isSummonEntityDAO() {}

func (v CharacterEntityDAO) MarshalJSON() ([]byte, error) {
	type alias CharacterEntityDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "CharacterEntityDAO",
		alias:              alias(v),
	})
}
