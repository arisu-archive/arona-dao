package stage

import (
	"encoding/json"
)

type GroundConditionObstacleStateChanged struct {
	GroundConditionBase
	State ObstacleState `json:"State"`
}

func (*GroundConditionObstacleStateChanged) isGroundCondition() {}

func (v GroundConditionObstacleStateChanged) MarshalJSON() ([]byte, error) {
	type alias GroundConditionObstacleStateChanged
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "GroundConditionObstacleStateChanged",
		alias:              alias(v),
	})
}
