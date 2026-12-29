package stage

import (
	"encoding/json"
)

type GroundCommandSetSkillDeckBase struct {
	GroundCommandBase
	CharacterId       int64   `json:"CharacterId"`
	CharacterLevel    int64   `json:"CharacterLevel"`
	CharacterGrade    int32   `json:"CharacterGrade"`
	CharacterPosition Vector2 `json:"CharacterPosition"`
	SkillGroupId      *string `json:"SkillGroupId"`
	SkillLevel        int32   `json:"SkillLevel"`
	SkillUseCount     int32   `json:"SkillUseCount"`
}

type GroundCommandSetSkillDeck struct {
	GroundCommandSetSkillDeckBase
}

func (*GroundCommandSetSkillDeck) isGroundCommand() {}

func (v GroundCommandSetSkillDeck) MarshalJSON() ([]byte, error) {
	type alias GroundCommandSetSkillDeck
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "GroundCommandSetSkillDeck",
		alias:              alias(v),
	})
}
