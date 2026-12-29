package stage

import (
	"encoding/json"
)

type GroundConditionClearGradeFindGift struct {
	GroundConditionBase
	UniqueName *string `json:"UniqueName"`
	ClearCount int32   `json:"ClearCount"`
}

func (*GroundConditionClearGradeFindGift) isGroundCondition() {}

func (v GroundConditionClearGradeFindGift) MarshalJSON() ([]byte, error) {
	type alias GroundConditionClearGradeFindGift
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "GroundConditionClearGradeFindGift",
		alias:              alias(v),
	})
}
