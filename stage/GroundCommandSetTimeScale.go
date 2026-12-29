package stage

import (
	"encoding/json"
)

type GroundCommandSetTimeScale struct {
	GroundCommandBase
	TimeScale              float32 `json:"TimeScale"`
	DurationInMilliseconds int32   `json:"DurationInMilliseconds"`
}

func (*GroundCommandSetTimeScale) isGroundCommand() {}

func (v GroundCommandSetTimeScale) MarshalJSON() ([]byte, error) {
	type alias GroundCommandSetTimeScale
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "GroundCommandSetTimeScale",
		alias:              alias(v),
	})
}
