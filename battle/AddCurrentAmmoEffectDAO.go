package battle

import (
	"encoding/json"
)

type AddCurrentAmmoEffectDAO struct {
	LogicEffectDAOBase
	AmmoCountToAdd int32 `json:"AmmoCountToAdd"`
}

func (*AddCurrentAmmoEffectDAO) isLogicEffectDAO() {}

func (v AddCurrentAmmoEffectDAO) MarshalJSON() ([]byte, error) {
	type alias AddCurrentAmmoEffectDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "AddCurrentAmmoEffectDAO",
		alias:              alias(v),
	})
}
