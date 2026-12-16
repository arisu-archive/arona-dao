package battle

import (
	"encoding/json"

	"github.com/arisu-archive/arona-flatbuffers/go/flatdata"
)

type HPRatioBoundaryGaugeEffectDAO struct {
	LogicEffectDAOBase
	HPRatioBoundary         *string               `json:"HPRatioBoundary"`
	UISeparateBoundaryIndex int32                 `json:"UISeparateBoundaryIndex"`
	UIPath                  *string               `json:"UIPath"`
	EndCondition            flatdata.EndCondition `json:"EndCondition"`
	EndConditionArgument    int32                 `json:"EndConditionArgument"`
	Dispellable             bool                  `json:"Dispellable"`
}

func (*HPRatioBoundaryGaugeEffectDAO) isLogicEffectDAO() {}

func (v HPRatioBoundaryGaugeEffectDAO) MarshalJSON() ([]byte, error) {
	type alias HPRatioBoundaryGaugeEffectDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "HPRatioBoundaryGaugeEffectDAO",
		alias:              alias(v),
	})
}
