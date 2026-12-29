package stage

import (
	"encoding/json"
)

type GroundCommandTemporaryCanUseSkillArea struct {
	GroundCommandBase
	OnOff                             bool    `json:"OnOff"`
	TemporaryCanUseSkillAreaCommandId *string `json:"TemporaryCanUseSkillAreaCommandId"`
}

func (*GroundCommandTemporaryCanUseSkillArea) isGroundCommand() {}

func (v GroundCommandTemporaryCanUseSkillArea) MarshalJSON() ([]byte, error) {
	type alias GroundCommandTemporaryCanUseSkillArea
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "GroundCommandTemporaryCanUseSkillArea",
		alias:              alias(v),
	})
}
