package stage

import (
	"encoding/json"
)

type GroundConditionEndFindGift struct {
	GroundConditionBase
	UniqueName *string                `json:"UniqueName"`
	Compare    EndFindGiftCompareType `json:"Compare"`
	ClearCount int32                  `json:"ClearCount"`
}

func (*GroundConditionEndFindGift) isGroundCondition() {}

func (v GroundConditionEndFindGift) MarshalJSON() ([]byte, error) {
	type alias GroundConditionEndFindGift
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "GroundConditionEndFindGift",
		alias:              alias(v),
	})
}
