package battle

import (
	"encoding/json"
)

type ReviveEffectDAO struct {
	LogicEffectDAOBase
	HPRecoverRate int64 `json:"HPRecoverRate"`
	ResetCoolTime bool  `json:"ResetCoolTime"`
}

func (*ReviveEffectDAO) isLogicEffectDAO() {}

func (v ReviveEffectDAO) MarshalJSON() ([]byte, error) {
	type alias ReviveEffectDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "ReviveEffectDAO",
		alias:              alias(v),
	})
}
