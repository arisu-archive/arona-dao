package battle

import (
	"encoding/json"

	"github.com/arisu-archive/arona-flatbuffers/go/flatdata"
)

type CountLogicEffectCategoryEffectDAO struct {
	LogicEffectDAOBase
	CountCategory              flatdata.LogicEffectCategory `json:"CountCategory"`
	Color0                     int32                        `json:"Color0"`
	Color1                     int32                        `json:"Color1"`
	Color2                     int32                        `json:"Color2"`
	Color3                     int32                        `json:"Color3"`
	Color4                     int32                        `json:"Color4"`
	Color5                     int32                        `json:"Color5"`
	Color6                     int32                        `json:"Color6"`
	Color7                     int32                        `json:"Color7"`
	Color8                     int32                        `json:"Color8"`
	Color9                     int32                        `json:"Color9"`
	ColorOver10                int32                        `json:"ColorOver10"`
	EndCondition               flatdata.EndCondition        `json:"EndCondition"`
	EndConditionArgument       *string                      `json:"EndConditionArgument"`
	EndConditionArgumentSecond *string                      `json:"EndConditionArgumentSecond"`
	Dispellable                bool                         `json:"Dispellable"`
}

func (*CountLogicEffectCategoryEffectDAO) isLogicEffectDAO() {}

func (v CountLogicEffectCategoryEffectDAO) MarshalJSON() ([]byte, error) {
	type alias CountLogicEffectCategoryEffectDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "CountLogicEffectCategoryEffectDAO",
		alias:              alias(v),
	})
}
