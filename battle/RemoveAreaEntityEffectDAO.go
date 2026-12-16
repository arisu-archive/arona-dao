package battle

import (
	"encoding/json"
)

type RemoveAreaEntityEffectDAO struct {
	LogicEffectDAOBase
	TargetAreaEntityName *string       `json:"TargetAreaEntityName"`
	RemoveAreaType       TargetingType `json:"RemoveAreaType"`
}

func (*RemoveAreaEntityEffectDAO) isLogicEffectDAO() {}

func (v RemoveAreaEntityEffectDAO) MarshalJSON() ([]byte, error) {
	type alias RemoveAreaEntityEffectDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "RemoveAreaEntityEffectDAO",
		alias:              alias(v),
	})
}
