package stage

import (
	"encoding/json"
)

type GroundCommandSetActiveSkillCardColider struct {
	GroundCommandBase
	Active bool `json:"Active"`
}

func (*GroundCommandSetActiveSkillCardColider) isGroundCommand() {}

func (v GroundCommandSetActiveSkillCardColider) MarshalJSON() ([]byte, error) {
	type alias GroundCommandSetActiveSkillCardColider
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "GroundCommandSetActiveSkillCardColider",
		alias:              alias(v),
	})
}
