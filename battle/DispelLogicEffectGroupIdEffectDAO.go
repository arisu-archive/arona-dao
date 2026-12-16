package battle

import (
	"encoding/json"
)

type DispelLogicEffectGroupIdEffectDAO struct {
	LogicEffectDAOBase
	LogicEffectGroupIdToDispel *string `json:"LogicEffectGroupIdToDispel"`
	DispelCount                int32   `json:"DispelCount"`
}

func (*DispelLogicEffectGroupIdEffectDAO) isLogicEffectDAO() {}

func (v DispelLogicEffectGroupIdEffectDAO) MarshalJSON() ([]byte, error) {
	type alias DispelLogicEffectGroupIdEffectDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "DispelLogicEffectGroupIdEffectDAO",
		alias:              alias(v),
	})
}
