package battle

import (
	"encoding/json"
)

type ReloadAmmoEffectDAO struct {
	LogicEffectDAOBase
}

func (*ReloadAmmoEffectDAO) isLogicEffectDAO() {}

func (v ReloadAmmoEffectDAO) MarshalJSON() ([]byte, error) {
	type alias ReloadAmmoEffectDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "ReloadAmmoEffectDAO",
		alias:              alias(v),
	})
}
