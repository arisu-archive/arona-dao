package battle

import (
	"encoding/json"

	"github.com/arisu-archive/arona-flatbuffers/go/flatdata"
)

type ExtraSkillCostChangeEffectDAO struct {
	LogicEffectDAOBase
	BaseAmount           int64                 `json:"BaseAmount"`
	Coefficient          int64                 `json:"Coefficient"`
	EndCondition         flatdata.EndCondition `json:"EndCondition"`
	EndConditionArgument int32                 `json:"EndConditionArgument"`
	Dispellable          bool                  `json:"Dispellable"`
}

func (*ExtraSkillCostChangeEffectDAO) isLogicEffectDAO() {}

func (v ExtraSkillCostChangeEffectDAO) MarshalJSON() ([]byte, error) {
	type alias ExtraSkillCostChangeEffectDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "ExtraSkillCostChangeEffectDAO",
		alias:              alias(v),
	})
}
