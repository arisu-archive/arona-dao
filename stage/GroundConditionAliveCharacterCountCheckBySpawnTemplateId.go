package stage

import (
	"encoding/json"
)

type GroundConditionAliveCharacterCountCheckBySpawnTemplateId struct {
	GroundConditionBase
	SpawnTemplateIds               []*string `json:"SpawnTemplateIds"`
	AliveCharacterCount            int32     `json:"AliveCharacterCount"`
	TriggerMaxCount                int32     `json:"TriggerMaxCount"`
	StartCharacterCountBeforeCheck int32     `json:"StartCharacterCountBeforeCheck"`
}

func (*GroundConditionAliveCharacterCountCheckBySpawnTemplateId) isGroundCondition() {}

func (v GroundConditionAliveCharacterCountCheckBySpawnTemplateId) MarshalJSON() ([]byte, error) {
	type alias GroundConditionAliveCharacterCountCheckBySpawnTemplateId
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "GroundConditionAliveCharacterCountCheckBySpawnTemplateId",
		alias:              alias(v),
	})
}
