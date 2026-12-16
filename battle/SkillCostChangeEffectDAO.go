package battle

import (
	"encoding/json"

	"github.com/arisu-archive/arona-flatbuffers/go/flatdata"
)

type SkillCostChangeEffectDAO struct {
	LogicEffectDAOBase
	BaseAmount                   int64                 `json:"BaseAmount"`
	Coefficient                  int64                 `json:"Coefficient"`
	EndCondition                 flatdata.EndCondition `json:"EndCondition"`
	EndConditionArgument         int32                 `json:"EndConditionArgument"`
	ApplyLogicEffectGroupIdStack *string               `json:"ApplyLogicEffectGroupIdStack"`
	Dispellable                  bool                  `json:"Dispellable"`
}

func (*SkillCostChangeEffectDAO) isLogicEffectDAO() {}

func (v SkillCostChangeEffectDAO) MarshalJSON() ([]byte, error) {
	type alias SkillCostChangeEffectDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "SkillCostChangeEffectDAO",
		alias:              alias(v),
	})
}
