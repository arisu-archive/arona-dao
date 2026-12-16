package battle

import (
	"encoding/json"

	"github.com/arisu-archive/arona-flatbuffers/go/flatdata"
)

type UseExclusiveHPBarEffectDAO struct {
	LogicEffectDAOBase
	UIPath               *string               `json:"UIPath"`
	EndCondition         flatdata.EndCondition `json:"EndCondition"`
	EndConditionArgument int32                 `json:"EndConditionArgument"`
	Dispellable          bool                  `json:"Dispellable"`
}

func (*UseExclusiveHPBarEffectDAO) isLogicEffectDAO() {}

func (v UseExclusiveHPBarEffectDAO) MarshalJSON() ([]byte, error) {
	type alias UseExclusiveHPBarEffectDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "UseExclusiveHPBarEffectDAO",
		alias:              alias(v),
	})
}
