package stage

import (
	"encoding/json"
)

type GroundCommandFadeOutIn struct {
	GroundCommandBase
	DelayBeforeFadeOut     float32 `json:"DelayBeforeFadeOut"`
	DelayBeforeFadeIn      float32 `json:"DelayBeforeFadeIn"`
	VisualDelayFadeInStart float32 `json:"VisualDelayFadeInStart"`
}

func (*GroundCommandFadeOutIn) isGroundCommand() {}

func (v GroundCommandFadeOutIn) MarshalJSON() ([]byte, error) {
	type alias GroundCommandFadeOutIn
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "GroundCommandFadeOutIn",
		alias:              alias(v),
	})
}
