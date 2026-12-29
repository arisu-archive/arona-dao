package stage

import (
	"encoding/json"

	"github.com/arisu-archive/arona-flatbuffers/go/flatdata"
)

type GroundCommandCharacterEmojiRepeat struct {
	GroundCommandBase
	EmojiEvent flatdata.EmojiEvent `json:"EmojiEvent"`
	LoopCount  int32               `json:"LoopCount"`
	IsPlay     bool                `json:"IsPlay"`
}

func (*GroundCommandCharacterEmojiRepeat) isGroundCommand() {}

func (v GroundCommandCharacterEmojiRepeat) MarshalJSON() ([]byte, error) {
	type alias GroundCommandCharacterEmojiRepeat
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "GroundCommandCharacterEmojiRepeat",
		alias:              alias(v),
	})
}
