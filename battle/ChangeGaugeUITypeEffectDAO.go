package battle

import (
	"encoding/json"
)

type ChangeGaugeUITypeEffectDAO struct {
	LogicEffectDAOBase
	UITypeToChange int32 `json:"UITypeToChange"`
}

func (*ChangeGaugeUITypeEffectDAO) isLogicEffectDAO() {}

func (v ChangeGaugeUITypeEffectDAO) MarshalJSON() ([]byte, error) {
	type alias ChangeGaugeUITypeEffectDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "ChangeGaugeUITypeEffectDAO",
		alias:              alias(v),
	})
}
