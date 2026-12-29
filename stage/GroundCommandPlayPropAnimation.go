package stage

import (
	"encoding/json"
)

type GroundCommandPlayPropAnimation struct {
	GroundCommandBase
	RepeatCount       int32   `json:"repeatCount"`
	PropKey           int32   `json:"propKey"`
	AnimationName     *string `json:"animationName"`
	StopWhenBattleEnd bool    `json:"stopWhenBattleEnd"`
}

func (*GroundCommandPlayPropAnimation) isGroundCommand() {}

func (v GroundCommandPlayPropAnimation) MarshalJSON() ([]byte, error) {
	type alias GroundCommandPlayPropAnimation
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "GroundCommandPlayPropAnimation",
		alias:              alias(v),
	})
}
