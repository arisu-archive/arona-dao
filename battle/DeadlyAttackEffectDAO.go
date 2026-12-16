package battle

import (
	"encoding/json"
)

type DeadlyAttackEffectDAO struct {
	LogicEffectDAOBase
	Amount           int64 `json:"Amount"`
	ForceFloaterHide bool  `json:"ForceFloaterHide"`
}

func (*DeadlyAttackEffectDAO) isLogicEffectDAO() {}

func (v DeadlyAttackEffectDAO) MarshalJSON() ([]byte, error) {
	type alias DeadlyAttackEffectDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "DeadlyAttackEffectDAO",
		alias:              alias(v),
	})
}
