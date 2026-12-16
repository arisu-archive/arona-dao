package battle

import (
	"encoding/json"
)

type AddCurrentATGEffectDAO struct {
	LogicEffectDAOBase
	Amount int64 `json:"Amount"`
}

func (*AddCurrentATGEffectDAO) isLogicEffectDAO() {}

func (v AddCurrentATGEffectDAO) MarshalJSON() ([]byte, error) {
	type alias AddCurrentATGEffectDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "AddCurrentATGEffectDAO",
		alias:              alias(v),
	})
}
