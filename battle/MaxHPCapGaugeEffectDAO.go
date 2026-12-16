package battle

import (
	"encoding/json"

	"github.com/arisu-archive/arona-flatbuffers/go/flatdata"
)

type MaxHPCapGaugeEffectDAO struct {
	LogicEffectDAOBase
	EndCondition               flatdata.EndCondition `json:"EndCondition"`
	EndConditionArgument       int32                 `json:"EndConditionArgument"`
	Dispellable                bool                  `json:"Dispellable"`
	MaxValue                   int32                 `json:"MaxValue"`
	ReduceValuePerHealPoint    int32                 `json:"ReduceValuePerHealPoint"`
	CapOverDeadlyAttackGroupId *string               `json:"CapOverDeadlyAttackGroupId"`
}

func (*MaxHPCapGaugeEffectDAO) isLogicEffectDAO() {}

func (v MaxHPCapGaugeEffectDAO) MarshalJSON() ([]byte, error) {
	type alias MaxHPCapGaugeEffectDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "MaxHPCapGaugeEffectDAO",
		alias:              alias(v),
	})
}
