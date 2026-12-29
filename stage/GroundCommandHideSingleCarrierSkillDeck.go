package stage

import (
	"encoding/json"
)

type GroundCommandHideSingleCarrierSkillDeck struct {
	GroundCommandBase
	HideOn             bool `json:"HideOn"`
	SkillCoolTimeReset bool `json:"SkillCoolTimeReset"`
}

func (*GroundCommandHideSingleCarrierSkillDeck) isGroundCommand() {}

func (v GroundCommandHideSingleCarrierSkillDeck) MarshalJSON() ([]byte, error) {
	type alias GroundCommandHideSingleCarrierSkillDeck
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "GroundCommandHideSingleCarrierSkillDeck",
		alias:              alias(v),
	})
}
