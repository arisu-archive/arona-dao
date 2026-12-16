package battle

import (
	"encoding/json"

	"github.com/arisu-archive/arona-flatbuffers/go/flatdata"
)

type AddGroggyByDamagedRatioEffectDAO struct {
	LogicEffectDAOBase
	EndCondition         flatdata.EndCondition `json:"EndCondition"`
	EndConditionArgument *string               `json:"EndConditionArgument"`
	GroggyRatioByDamaged int64                 `json:"GroggyRatioByDamaged"`
	Dispellable          bool                  `json:"Dispellable"`
}

func (*AddGroggyByDamagedRatioEffectDAO) isLogicEffectDAO() {}

func (v AddGroggyByDamagedRatioEffectDAO) MarshalJSON() ([]byte, error) {
	type alias AddGroggyByDamagedRatioEffectDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "AddGroggyByDamagedRatioEffectDAO",
		alias:              alias(v),
	})
}
