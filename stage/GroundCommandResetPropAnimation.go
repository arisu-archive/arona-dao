package stage

import (
	"encoding/json"
)

type GroundCommandResetPropAnimation struct {
	GroundCommandBase
	PropKey       int32   `json:"propKey"`
	AnimationName *string `json:"animationName"`
}

func (*GroundCommandResetPropAnimation) isGroundCommand() {}

func (v GroundCommandResetPropAnimation) MarshalJSON() ([]byte, error) {
	type alias GroundCommandResetPropAnimation
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "GroundCommandResetPropAnimation",
		alias:              alias(v),
	})
}
