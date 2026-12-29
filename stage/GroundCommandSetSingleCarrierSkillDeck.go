package stage

import (
	"encoding/json"
)

type GroundCommandSetSingleCarrierSkillDeck struct {
	GroundCommandBase
	PrefabPath       *string            `json:"prefabPath"`
	CharacterId      int64              `json:"characterId"`
	CharacterLevel   int32              `json:"characterLevel"`
	CharacterGrade   int32              `json:"characterGrade"`
	CarrierDataInfos []*CarrierDataInfo `json:"carrierDataInfos"`
}

func (*GroundCommandSetSingleCarrierSkillDeck) isGroundCommand() {}

func (v GroundCommandSetSingleCarrierSkillDeck) MarshalJSON() ([]byte, error) {
	type alias GroundCommandSetSingleCarrierSkillDeck
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "GroundCommandSetSingleCarrierSkillDeck",
		alias:              alias(v),
	})
}
