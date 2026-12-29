package stage

import (
	"encoding/json"
)

type GroundCommandChangeSkillCard struct {
	GroundCommandBase
	SkillCardIndex int32 `json:"SkillCardIndex"`
	CharacterId    int64 `json:"CharacterId"`
}

func (*GroundCommandChangeSkillCard) isGroundCommand() {}

func (v GroundCommandChangeSkillCard) MarshalJSON() ([]byte, error) {
	type alias GroundCommandChangeSkillCard
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "GroundCommandChangeSkillCard",
		alias:              alias(v),
	})
}
