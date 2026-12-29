package stage

import (
	"encoding/json"
)

type GroundConditionAllyCostCount struct {
	GroundConditionBase
	AllyCostCount float32 `json:"AllyCostCount"`
}

func (*GroundConditionAllyCostCount) isGroundCondition() {}

func (v GroundConditionAllyCostCount) MarshalJSON() ([]byte, error) {
	type alias GroundConditionAllyCostCount
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "GroundConditionAllyCostCount",
		alias:              alias(v),
	})
}
