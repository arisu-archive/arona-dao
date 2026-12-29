package stage

import (
	"encoding/json"
)

type GroundCommandAddSkillCost struct {
	GroundCommandBase
	Cost int32 `json:"cost"`
}

func (*GroundCommandAddSkillCost) isGroundCommand() {}

func (v GroundCommandAddSkillCost) MarshalJSON() ([]byte, error) {
	type alias GroundCommandAddSkillCost
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "GroundCommandAddSkillCost",
		alias:              alias(v),
	})
}
