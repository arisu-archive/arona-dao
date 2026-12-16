package battle

import (
	"encoding/json"
)

type HealConvertDamageEffectDAO struct {
	LogicEffectDAOBase
	TransferRatio                int64                `json:"TransferRatio"`
	Duration                     int64                `json:"Duration"`
	Dispellable                  bool                 `json:"Dispellable"`
	DamageCheckGroupID           *string              `json:"DamageCheckGroupID"`
	TransferredHealDamageGroupID *string              `json:"TransferredHealDamageGroupID"`
	ApplyDamageRatio             DamageRatioApplyType `json:"ApplyDamageRatio"`
	ApplyDamageRatio2            DamageRatioApplyType `json:"ApplyDamageRatio2"`
}

func (*HealConvertDamageEffectDAO) isLogicEffectDAO() {}

func (v HealConvertDamageEffectDAO) MarshalJSON() ([]byte, error) {
	type alias HealConvertDamageEffectDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "HealConvertDamageEffectDAO",
		alias:              alias(v),
	})
}
