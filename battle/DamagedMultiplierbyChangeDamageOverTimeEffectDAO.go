package battle

import (
	"encoding/json"

	"github.com/arisu-archive/arona-flatbuffers/go/flatdata"
)

type DamagedMultiplierbyChangeDamageOverTimeEffectDAO struct {
	LogicEffectDAOBase
	AddRate                    int64                 `json:"AddRate"`
	ApplyLogicEffectTemplateId *string               `json:"ApplyLogicEffectTemplateId"`
	RemoveCondition            flatdata.EndCondition `json:"RemoveCondition"`
	RemoveConditionArgument    *string               `json:"RemoveConditionArgument"`
	IsDispellable              bool                  `json:"IsDispellable"`
}

func (*DamagedMultiplierbyChangeDamageOverTimeEffectDAO) isLogicEffectDAO() {}

func (v DamagedMultiplierbyChangeDamageOverTimeEffectDAO) MarshalJSON() ([]byte, error) {
	type alias DamagedMultiplierbyChangeDamageOverTimeEffectDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "DamagedMultiplierbyChangeDamageOverTimeEffectDAO",
		alias:              alias(v),
	})
}
