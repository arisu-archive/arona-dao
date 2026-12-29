package stage

import (
	"encoding/json"
)

type GroundConditionObstacleDestroyed struct {
	GroundConditionBase
}

func (*GroundConditionObstacleDestroyed) isGroundCondition() {}

func (v GroundConditionObstacleDestroyed) MarshalJSON() ([]byte, error) {
	type alias GroundConditionObstacleDestroyed
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "GroundConditionObstacleDestroyed",
		alias:              alias(v),
	})
}
