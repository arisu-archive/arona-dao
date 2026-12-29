package stage

import (
	"encoding/json"
)

type GroundConditionGroundEventRaised struct {
	GroundConditionBase
	EventName              *string `json:"EventName"`
	TriggerMaxCount        int32   `json:"TriggerMaxCount"`
	EventNameCommandFinish *string `json:"EventNameCommandFinish"`
}

func (*GroundConditionGroundEventRaised) isGroundCondition() {}

func (v GroundConditionGroundEventRaised) MarshalJSON() ([]byte, error) {
	type alias GroundConditionGroundEventRaised
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "GroundConditionGroundEventRaised",
		alias:              alias(v),
	})
}
