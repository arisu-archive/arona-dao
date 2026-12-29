package stage

import (
	"encoding/json"
)

type GroundCommandSetSkillDeckDecagram struct {
	GroundCommandSetSkillDeckBase
	AutoUseDelay     int32                                  `json:"AutoUseDelay"`
	InitialAbilities []*SetSkillDeckDecagramInitAbilityInfo `json:"InitialAbilities"`
}

func (*GroundCommandSetSkillDeckDecagram) isGroundCommand() {}

func (v GroundCommandSetSkillDeckDecagram) MarshalJSON() ([]byte, error) {
	type alias GroundCommandSetSkillDeckDecagram
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "GroundCommandSetSkillDeckDecagram",
		alias:              alias(v),
	})
}
