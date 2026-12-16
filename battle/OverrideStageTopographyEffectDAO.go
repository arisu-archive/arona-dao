package battle

import (
	"encoding/json"

	"github.com/arisu-archive/arona-flatbuffers/go/flatdata"
)

type OverrideStageTopographyEffectDAO struct {
	LogicEffectDAOBase
	EndCondition               flatdata.EndCondition    `json:"EndCondition"`
	EndConditionArgumentFirst  *string                  `json:"EndConditionArgumentFirst"`
	EndConditionArgumentSecond *string                  `json:"EndConditionArgumentSecond"`
	StageTopography            flatdata.StageTopography `json:"StageTopography"`
}

func (*OverrideStageTopographyEffectDAO) isLogicEffectDAO() {}

func (v OverrideStageTopographyEffectDAO) MarshalJSON() ([]byte, error) {
	type alias OverrideStageTopographyEffectDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "OverrideStageTopographyEffectDAO",
		alias:              alias(v),
	})
}
