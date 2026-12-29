package stage

import (
	"encoding/json"
)

type GroundCommandFadeOutInV2 struct {
	GroundCommandBase
	FadeOutOngoingDurationMs int32 `json:"FadeOutOngoingDurationMs"`
	FadeOutKeepDurationMs    int32 `json:"FadeOutKeepDurationMs"`
	FadeInOngoingDurationMs  int32 `json:"FadeInOngoingDurationMs"`
	FadeColorR               int32 `json:"FadeColorR"`
	FadeColorG               int32 `json:"FadeColorG"`
	FadeColorB               int32 `json:"FadeColorB"`
}

func (*GroundCommandFadeOutInV2) isGroundCommand() {}

func (v GroundCommandFadeOutInV2) MarshalJSON() ([]byte, error) {
	type alias GroundCommandFadeOutInV2
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "GroundCommandFadeOutInV2",
		alias:              alias(v),
	})
}
