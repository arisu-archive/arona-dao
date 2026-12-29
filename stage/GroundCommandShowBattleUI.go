package stage

import (
	"encoding/json"
)

type GroundCommandShowBattleUI struct {
	GroundCommandBase
	DisappearInstantly  bool   `json:"DisappearInstantly"`
	IsShowBattleUI      bool   `json:"IsShowBattleUI"`
	IsShowEmoji         bool   `json:"IsShowEmoji"`
	IsShowSpeechBubble  bool   `json:"IsShowSpeechBubble"`
	ShowBattleStartSign bool   `json:"ShowBattleStartSign"`
	SoundOn             bool   `json:"SoundOn"`
	BGMOn               bool   `json:"BGMOn"`
	BGMId               *int64 `json:"BGMId"`
}

func (*GroundCommandShowBattleUI) isGroundCommand() {}

func (v GroundCommandShowBattleUI) MarshalJSON() ([]byte, error) {
	type alias GroundCommandShowBattleUI
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "GroundCommandShowBattleUI",
		alias:              alias(v),
	})
}
