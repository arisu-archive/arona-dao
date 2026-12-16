package battle

import (
	"encoding/json"

	"github.com/arisu-archive/arona-flatbuffers/go/flatdata"
)

type ThermometerChangeByCurrentHPEffectDAO struct {
	LogicEffectDAOBase
	ThermometerRangeSet  *string               `json:"ThermometerRangeSet"`
	UIPath               *string               `json:"UIPath"`
	EndCondition         flatdata.EndCondition `json:"EndCondition"`
	EndConditionArgument int32                 `json:"EndConditionArgument"`
	Dispellable          bool                  `json:"Dispellable"`
}

func (*ThermometerChangeByCurrentHPEffectDAO) isLogicEffectDAO() {}

func (v ThermometerChangeByCurrentHPEffectDAO) MarshalJSON() ([]byte, error) {
	type alias ThermometerChangeByCurrentHPEffectDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "ThermometerChangeByCurrentHPEffectDAO",
		alias:              alias(v),
	})
}
