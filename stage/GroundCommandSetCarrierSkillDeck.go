package stage

import (
	"encoding/json"
)

type GroundCommandSetCarrierSkillDeck struct {
	GroundCommandBase
	CharacterId              int64              `json:"characterId"`
	CharacterLevel           int32              `json:"characterLevel"`
	CharacterGrade           int32              `json:"characterGrade"`
	CarrierDataInfos         []*CarrierDataInfo `json:"carrierDataInfos"`
	NotUseDefaultSkillSlotUI bool               `json:"NotUseDefaultSkillSlotUI"`
}

func (*GroundCommandSetCarrierSkillDeck) isGroundCommand() {}

func (v GroundCommandSetCarrierSkillDeck) MarshalJSON() ([]byte, error) {
	type alias GroundCommandSetCarrierSkillDeck
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "GroundCommandSetCarrierSkillDeck",
		alias:              alias(v),
	})
}
