package battle

import (
	"encoding/json"

	"github.com/arisu-archive/arona-flatbuffers/go/flatdata"
)

type CostOverloadEnableEffectDAO struct {
	LogicEffectDAOBase
	EndCondition         flatdata.EndCondition `json:"EndCondition"`
	EndConditionArgument int32                 `json:"EndConditionArgument"`
	Dispellable          bool                  `json:"Dispellable"`
}

func (*CostOverloadEnableEffectDAO) isLogicEffectDAO() {}

func (v CostOverloadEnableEffectDAO) MarshalJSON() ([]byte, error) {
	type alias CostOverloadEnableEffectDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "CostOverloadEnableEffectDAO",
		alias:              alias(v),
	})
}
