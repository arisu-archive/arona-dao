package battle

import (
	"encoding/json"
)

type AdditionalUISetEffectDAO struct {
	LogicEffectDAOBase
	UIPath      *string `json:"UIPath"`
	DataKeyList *string `json:"DataKeyList"`
	DataValList *string `json:"DataValList"`
	DecoKeyList *string `json:"DecoKeyList"`
	DecoValList *string `json:"DecoValList"`
}

func (*AdditionalUISetEffectDAO) isLogicEffectDAO() {}

func (v AdditionalUISetEffectDAO) MarshalJSON() ([]byte, error) {
	type alias AdditionalUISetEffectDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "AdditionalUISetEffectDAO",
		alias:              alias(v),
	})
}
