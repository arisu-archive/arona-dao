package stage

import (
	"encoding/json"
)

type GroundCommandCurrentBGMChange struct {
	GroundCommandBase
	BGMIdToChange     int64              `json:"BGMIdToChange"`
	PlayStartPoint    PlayStartPointType `json:"PlayStartPoint"`
	PlayEndPoint      PlayEndPointType   `json:"PlayEndPoint"`
	FadeOutTime       int32              `json:"FadeOutTime"`
	FadeInTime        int32              `json:"FadeInTime"`
	FadeOutTimeSecond float32            `json:"FadeOutTimeSecond"`
	FadeInTimeSecond  float32            `json:"FadeInTimeSecond"`
}

func (*GroundCommandCurrentBGMChange) isGroundCommand() {}

func (v GroundCommandCurrentBGMChange) MarshalJSON() ([]byte, error) {
	type alias GroundCommandCurrentBGMChange
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "GroundCommandCurrentBGMChange",
		alias:              alias(v),
	})
}
