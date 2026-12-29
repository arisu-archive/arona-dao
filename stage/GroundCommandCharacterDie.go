package stage

import (
	"encoding/json"
)

type GroundCommandCharacterDie struct {
	GroundCommandBase
	CharacterCommandIdList       []*string `json:"CharacterCommandIdList"`
	CharacterSpawnTemplateIdList []*string `json:"CharacterSpawnTemplateIdList"`
}

func (*GroundCommandCharacterDie) isGroundCommand() {}

func (v GroundCommandCharacterDie) MarshalJSON() ([]byte, error) {
	type alias GroundCommandCharacterDie
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "GroundCommandCharacterDie",
		alias:              alias(v),
	})
}
