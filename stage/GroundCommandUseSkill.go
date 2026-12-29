package stage

import (
	"encoding/json"
)

type GroundCommandUseSkill struct {
	GroundCommandBase
	TargetCharacterCommandId []*string `json:"TargetCharacterCommandId"`
	CreateCharacterStat      bool      `json:"CreateCharacterStat"`
	CharacterId              int64     `json:"CharacterId"`
	CharacterLevel           int64     `json:"CharacterLevel"`
	CharacterGrade           int32     `json:"CharacterGrade"`
	Interval                 int64     `json:"Interval"`
	SkillGroupId             *string   `json:"SkillGroupId"`
	SkillLevel               int32     `json:"SkillLevel"`
	ExecuterLevel            int32     `json:"ExecuterLevel"`
	CharacterGroup           GroupTag  `json:"CharacterGroup"`
}

func (*GroundCommandUseSkill) isGroundCommand() {}

func (v GroundCommandUseSkill) MarshalJSON() ([]byte, error) {
	type alias GroundCommandUseSkill
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "GroundCommandUseSkill",
		alias:              alias(v),
	})
}
