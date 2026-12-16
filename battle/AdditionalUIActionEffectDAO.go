package battle

import (
	"encoding/json"
)

type AdditionalUIActionEffectDAO struct {
	LogicEffectDAOBase
	UIPath        *string `json:"UIPath"`
	ActionKeyList *string `json:"ActionKeyList"`
	DecoKeyList   *string `json:"DecoKeyList"`
	DecoValList   *string `json:"DecoValList"`
}

func (*AdditionalUIActionEffectDAO) isLogicEffectDAO() {}

func (v AdditionalUIActionEffectDAO) MarshalJSON() ([]byte, error) {
	type alias AdditionalUIActionEffectDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "AdditionalUIActionEffectDAO",
		alias:              alias(v),
	})
}
