package stage

import (
	"encoding/json"

	"github.com/arisu-archive/arona-flatbuffers/go/flatdata"
)

type GroundCommandCharacterSpeechBubble struct {
	GroundCommandBase
	DialogLocalizeEtcKey *string                   `json:"DialogLocalizeEtcKey"`
	DialogType           flatdata.BattleDialogType `json:"DialogType"`
	DurationMilisecond   int64                     `json:"DurationMilisecond"`
	Offset               Vector2                   `json:"Offset"`
}

func (*GroundCommandCharacterSpeechBubble) isGroundCommand() {}

func (v GroundCommandCharacterSpeechBubble) MarshalJSON() ([]byte, error) {
	type alias GroundCommandCharacterSpeechBubble
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "GroundCommandCharacterSpeechBubble",
		alias:              alias(v),
	})
}
