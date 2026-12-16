package battle

import (
	"encoding/json"

	"github.com/arisu-archive/arona-flatbuffers/go/flatdata"
)

type ThermometerRangeSetEffectDAO struct {
	LogicEffectDAOBase
	ThermometerUIIndex   int32                 `json:"ThermometerUIIndex"`
	MinHPRatioBoundary   int32                 `json:"MinHPRatioBoundary"`
	MaxHPRatioBoundary   int32                 `json:"MaxHPRatioBoundary"`
	EndCondition         flatdata.EndCondition `json:"EndCondition"`
	EndConditionArgument int32                 `json:"EndConditionArgument"`
	Dispellable          bool                  `json:"Dispellable"`
}

func (*ThermometerRangeSetEffectDAO) isLogicEffectDAO() {}

func (v ThermometerRangeSetEffectDAO) MarshalJSON() ([]byte, error) {
	type alias ThermometerRangeSetEffectDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "ThermometerRangeSetEffectDAO",
		alias:              alias(v),
	})
}
