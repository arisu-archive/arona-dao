package battle

import (
	"encoding/json"

	"github.com/arisu-archive/arona-flatbuffers/go/flatdata"
)

type ApplyLogicDispelCountEffectDAO struct {
	LogicEffectDAOBase
	DispelActionType         DispelActionType      `json:"DispelActionType"`
	DispelCountCondition     int32                 `json:"DispelCountCondition"`
	ApplyLogicEffect         *string               `json:"ApplyLogicEffect"`
	EndCondition             flatdata.EndCondition `json:"EndCondition"`
	EndConditionArgument     int32                 `json:"EndConditionArgument"`
	Dispellable              bool                  `json:"Dispellable"`
	IgnoreLogicEffectGroupId *string               `json:"IgnoreLogicEffectGroupId"`
	CountTargetCategory      *string               `json:"CountTargetCategory"`
}

func (*ApplyLogicDispelCountEffectDAO) isLogicEffectDAO() {}

func (v ApplyLogicDispelCountEffectDAO) MarshalJSON() ([]byte, error) {
	type alias ApplyLogicDispelCountEffectDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "ApplyLogicDispelCountEffectDAO",
		alias:              alias(v),
	})
}
