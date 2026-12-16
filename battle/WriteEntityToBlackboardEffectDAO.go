package battle

import (
	"encoding/json"
)

type WriteEntityToBlackboardEffectDAO struct {
	LogicEffectDAOBase
	TargetSideFilter     TargetSideId      `json:"TargetSideFilter"`
	BlackboardKeyType    BlackboardKeyType `json:"BlackboardKeyType"`
	BlackboardKeyToWrite *string           `json:"BlackboardKeyToWrite"`
}

func (*WriteEntityToBlackboardEffectDAO) isLogicEffectDAO() {}

func (v WriteEntityToBlackboardEffectDAO) MarshalJSON() ([]byte, error) {
	type alias WriteEntityToBlackboardEffectDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "WriteEntityToBlackboardEffectDAO",
		alias:              alias(v),
	})
}
