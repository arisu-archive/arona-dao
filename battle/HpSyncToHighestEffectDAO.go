package battle

import (
	"encoding/json"
)

type HpSyncToHighestEffectDAO struct {
	LogicEffectDAOBase
	LinkedEntityLogicEffectTemplateId *string `json:"LinkedEntityLogicEffectTemplateId"`
	UIPath                            *string `json:"UIPath"`
}

func (*HpSyncToHighestEffectDAO) isLogicEffectDAO() {}

func (v HpSyncToHighestEffectDAO) MarshalJSON() ([]byte, error) {
	type alias HpSyncToHighestEffectDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "HpSyncToHighestEffectDAO",
		alias:              alias(v),
	})
}
