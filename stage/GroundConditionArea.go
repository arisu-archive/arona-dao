package stage

import (
	"encoding/json"
)

type GroundConditionArea struct {
	GroundConditionBase
	SpawnTemplateId     *string         `json:"SpawnTemplateId"`
	Shape               AreaShapeType   `json:"Shape"`
	Target              AreaTargetType  `json:"Target"`
	Trigger             AreaTriggerType `json:"Trigger"`
	StayTime            int64           `json:"StayTime"`
	Position            Vector3         `json:"Position"`
	Rect                *RectData       `json:"Rect"`
	Circle              *CircleData     `json:"Circle"`
	InactivateWhenStart bool            `json:"InactivateWhenStart"`
}

func (*GroundConditionArea) isGroundCondition() {}

func (v GroundConditionArea) MarshalJSON() ([]byte, error) {
	type alias GroundConditionArea
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "GroundConditionArea",
		alias:              alias(v),
	})
}
