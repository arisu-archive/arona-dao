package battle

import (
	"encoding/json"

	"github.com/arisu-archive/arona-flatbuffers/go/flatdata"
)

type StartStatusLevelIndicatorEffectDAO struct {
	LogicEffectDAOBase
	LogicEffectTemplateForApplyStatusLevel *string               `json:"LogicEffectTemplateForApplyStatusLevel"`
	UIPath                                 *string               `json:"UIPath"`
	MaxStatusLevel                         int32                 `json:"MaxStatusLevel"`
	EndCondition                           flatdata.EndCondition `json:"EndCondition"`
	EndConditionArgument                   int32                 `json:"EndConditionArgument"`
	Dispellable                            bool                  `json:"Dispellable"`
}

func (*StartStatusLevelIndicatorEffectDAO) isLogicEffectDAO() {}

func (v StartStatusLevelIndicatorEffectDAO) MarshalJSON() ([]byte, error) {
	type alias StartStatusLevelIndicatorEffectDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "StartStatusLevelIndicatorEffectDAO",
		alias:              alias(v),
	})
}
