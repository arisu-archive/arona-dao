package stage

import (
	"encoding/json"
)

type GroundCommandPlayScenario struct {
	GroundCommandBase
	ScenarioGroupIds []int64 `json:"ScenarioGroupIds"`
	UnloadOnStart    bool    `json:"UnloadOnStart"`
}

func (*GroundCommandPlayScenario) isGroundCommand() {}

func (v GroundCommandPlayScenario) MarshalJSON() ([]byte, error) {
	type alias GroundCommandPlayScenario
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "GroundCommandPlayScenario",
		alias:              alias(v),
	})
}
