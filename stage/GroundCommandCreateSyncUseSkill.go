package stage

import (
	"encoding/json"
)

type GroundCommandCreateSyncUseSkill struct {
	GroundCommandBase
	CoolDownInMilliSeconds int32 `json:"CoolDownInMilliSeconds"`
	SyncUseSkillGroupId    int32 `json:"SyncUseSkillGroupId"`
	IsAllyGroup            bool  `json:"IsAllyGroup"`
}

func (*GroundCommandCreateSyncUseSkill) isGroundCommand() {}

func (v GroundCommandCreateSyncUseSkill) MarshalJSON() ([]byte, error) {
	type alias GroundCommandCreateSyncUseSkill
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "GroundCommandCreateSyncUseSkill",
		alias:              alias(v),
	})
}
