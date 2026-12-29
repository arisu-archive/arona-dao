package stage

import (
	"encoding/json"
)

type GroundConditionAreaAlwaysCheck struct {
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

func (*GroundConditionAreaAlwaysCheck) isGroundCondition() {}

func (v GroundConditionAreaAlwaysCheck) MarshalJSON() ([]byte, error) {
	type alias GroundConditionAreaAlwaysCheck
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "GroundConditionAreaAlwaysCheck",
		alias:              alias(v),
	})
}
