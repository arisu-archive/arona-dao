package stage

import (
	"encoding/json"
)

type GroundCommandDestroyObstacle struct {
	GroundCommandBase
}

func (*GroundCommandDestroyObstacle) isGroundCommand() {}

func (v GroundCommandDestroyObstacle) MarshalJSON() ([]byte, error) {
	type alias GroundCommandDestroyObstacle
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "GroundCommandDestroyObstacle",
		alias:              alias(v),
	})
}
