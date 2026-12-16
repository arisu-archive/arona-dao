package battle

import (
	"encoding/json"
)

type DamageTransferEffectDAO struct {
	LogicEffectDAOBase
	Duration                       int64   `json:"Duration"`
	TransferRatio                  int64   `json:"TransferRatio"`
	IsDispellable                  bool    `json:"IsDispellable"`
	TransferredDamageEffectGroupId *string `json:"TransferredDamageEffectGroupId"`
	TransferredDamageEffectLevel   int32   `json:"TransferredDamageEffectLevel"`
}

func (*DamageTransferEffectDAO) isLogicEffectDAO() {}

func (v DamageTransferEffectDAO) MarshalJSON() ([]byte, error) {
	type alias DamageTransferEffectDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "DamageTransferEffectDAO",
		alias:              alias(v),
	})
}
