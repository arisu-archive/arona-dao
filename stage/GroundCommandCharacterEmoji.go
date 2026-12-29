package stage

import (
	"encoding/json"

	"github.com/arisu-archive/arona-flatbuffers/go/flatdata"
)

type GroundCommandCharacterEmoji struct {
	GroundCommandBase
	EmojiEvent       flatdata.EmojiEvent `json:"EmojiEvent"`
	UseWorldPosition bool                `json:"UseWorldPosition"`
	WorldPosition    Vector3             `json:"WorldPosition"`
	ShowPosition     EmojiSide           `json:"ShowPosition"`
}

func (*GroundCommandCharacterEmoji) isGroundCommand() {}

func (v GroundCommandCharacterEmoji) MarshalJSON() ([]byte, error) {
	type alias GroundCommandCharacterEmoji
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "GroundCommandCharacterEmoji",
		alias:              alias(v),
	})
}
