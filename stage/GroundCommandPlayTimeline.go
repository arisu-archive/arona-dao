package stage

import (
	"encoding/json"
)

type GroundCommandPlayTimeline struct {
	GroundCommandBase
	TimelinePath                 *string `json:"TimelinePath"`
	UseGameTime                  bool    `json:"UseGameTime"`
	CanSkip                      bool    `json:"CanSkip"`
	FadeInImmediately            bool    `json:"FadeInImmediately"`
	FadeInWhenStart              bool    `json:"FadeInWhenStart"`
	FadeOutInWhenEnd             bool    `json:"FadeOutInWhenEnd"`
	FadeInWhenEnd                bool    `json:"FadeInWhenEnd"`
	ForceExecuteEndTimeOnPlaying int64   `json:"ForceExecuteEndTimeOnPlaying"`
}

func (*GroundCommandPlayTimeline) isGroundCommand() {}

func (v GroundCommandPlayTimeline) MarshalJSON() ([]byte, error) {
	type alias GroundCommandPlayTimeline
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "GroundCommandPlayTimeline",
		alias:              alias(v),
	})
}
