package battle

import (
	"encoding/json"
)

type ImmediateKillEffectDAO struct {
	LogicEffectDAOBase
	IgnoreImmortal     bool `json:"IgnoreImmortal"`
	IgnoreAppliedCheat bool `json:"IgnoreAppliedCheat"`
}

func (*ImmediateKillEffectDAO) isLogicEffectDAO() {}

func (v ImmediateKillEffectDAO) MarshalJSON() ([]byte, error) {
	type alias ImmediateKillEffectDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "ImmediateKillEffectDAO",
		alias:              alias(v),
	})
}
