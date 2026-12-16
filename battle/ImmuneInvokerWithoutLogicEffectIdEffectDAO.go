package battle

import (
	"encoding/json"
)

type ImmuneInvokerWithoutLogicEffectIdEffectDAO struct {
	ImmuneInvokerLogicEffectIdCondtionEffectDAO
}

func (*ImmuneInvokerWithoutLogicEffectIdEffectDAO) isLogicEffectDAO() {}

func (v ImmuneInvokerWithoutLogicEffectIdEffectDAO) MarshalJSON() ([]byte, error) {
	type alias ImmuneInvokerWithoutLogicEffectIdEffectDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "ImmuneInvokerWithoutLogicEffectIdEffectDAO",
		alias:              alias(v),
	})
}
