package battle

import (
	"encoding/json"
)

type RemoveVisualEffectsEffectDAO struct {
	LogicEffectDAOBase
	TargetEffectPrefabName *string `json:"TargetEffectPrefabName"`
}

func (*RemoveVisualEffectsEffectDAO) isLogicEffectDAO() {}

func (v RemoveVisualEffectsEffectDAO) MarshalJSON() ([]byte, error) {
	type alias RemoveVisualEffectsEffectDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "RemoveVisualEffectsEffectDAO",
		alias:              alias(v),
	})
}
