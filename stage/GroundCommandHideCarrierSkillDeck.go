package stage

import (
	"encoding/json"
)

type GroundCommandHideCarrierSkillDeck struct {
	GroundCommandBase
	HideOn             bool `json:"HideOn"`
	SkillCoolTimeReset bool `json:"SkillCoolTimeReset"`
}

func (*GroundCommandHideCarrierSkillDeck) isGroundCommand() {}

func (v GroundCommandHideCarrierSkillDeck) MarshalJSON() ([]byte, error) {
	type alias GroundCommandHideCarrierSkillDeck
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "GroundCommandHideCarrierSkillDeck",
		alias:              alias(v),
	})
}
