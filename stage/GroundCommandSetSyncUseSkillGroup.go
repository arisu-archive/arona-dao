package stage

import (
	"encoding/json"
)

type GroundCommandSetSyncUseSkillGroup struct {
	GroundCommandBase
	SyncUseSkillGroupId int32     `json:"SyncUseSkillGroupId"`
	SkillSlot           SkillSlot `json:"SkillSlot"`
	IsAdd               bool      `json:"IsAdd"`
	IsAllyGroup         bool      `json:"IsAllyGroup"`
}

func (*GroundCommandSetSyncUseSkillGroup) isGroundCommand() {}

func (v GroundCommandSetSyncUseSkillGroup) MarshalJSON() ([]byte, error) {
	type alias GroundCommandSetSyncUseSkillGroup
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "GroundCommandSetSyncUseSkillGroup",
		alias:              alias(v),
	})
}
