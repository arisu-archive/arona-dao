package battle

import (
	"encoding/json"
)

type ImmuneInvokerWithLogicEffectIdEffectDAO struct {
	ImmuneInvokerLogicEffectIdCondtionEffectDAO
}

func (*ImmuneInvokerWithLogicEffectIdEffectDAO) isLogicEffectDAO() {}

func (v ImmuneInvokerWithLogicEffectIdEffectDAO) MarshalJSON() ([]byte, error) {
	type alias ImmuneInvokerWithLogicEffectIdEffectDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "ImmuneInvokerWithLogicEffectIdEffectDAO",
		alias:              alias(v),
	})
}
