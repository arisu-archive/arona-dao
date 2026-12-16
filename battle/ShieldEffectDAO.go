package battle

import (
	"encoding/json"

	"github.com/arisu-archive/arona-flatbuffers/go/flatdata"
)

type ShieldEffectDAO struct {
	LogicEffectDAOBase
	BaseAmount                        int64             `json:"BaseAmount"`
	TargetStatType                    flatdata.StatType `json:"TargetStatType"`
	TargetCoefficientAmount           int64             `json:"TargetCoefficientAmount"`
	CasterStatType                    flatdata.StatType `json:"CasterStatType"`
	CasterCoefficientAmount           int64             `json:"CasterCoefficientAmount"`
	Duration                          int64             `json:"Duration"`
	IsDispellable                     bool              `json:"IsDispellable"`
	ChangeRateByCost                  *string           `json:"ChangeRateByCost"`
	ShieldPriority                    int32             `json:"ShieldPriority"`
	ShieldId                          *string           `json:"ShieldId"`
	ShieldLeftoverConversionCondition *string           `json:"ShieldLeftoverConversionCondition"`
	LeftoverConvertRate               int64             `json:"LeftoverConvertRate"`
	LogicEffectGroupIdInsteadShield   *string           `json:"LogicEffectGroupIdInsteadShield"`
	LogicEffectGroupIdForApplyHeal    *string           `json:"LogicEffectGroupIdForApplyHeal"`
}

func (*ShieldEffectDAO) isLogicEffectDAO() {}

func (v ShieldEffectDAO) MarshalJSON() ([]byte, error) {
	type alias ShieldEffectDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "ShieldEffectDAO",
		alias:              alias(v),
	})
}
