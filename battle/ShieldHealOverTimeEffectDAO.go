package battle

import (
	"encoding/json"

	"github.com/arisu-archive/arona-flatbuffers/go/flatdata"
)

type ShieldHealOverTimeEffectDAO struct {
	LogicEffectDAOBase
	Amount           int64             `json:"Amount"`
	BonusSource      flatdata.StatType `json:"BonusSource"`
	BonusRate        int64             `json:"BonusRate"`
	Duration         int32             `json:"Duration"`
	Period           int32             `json:"Period"`
	IsDispellable    bool              `json:"IsDispellable"`
	ShieldId         *string           `json:"ShieldId"`
	ForceFloaterHide bool              `json:"ForceFloaterHide"`
}

func (*ShieldHealOverTimeEffectDAO) isLogicEffectDAO() {}

func (v ShieldHealOverTimeEffectDAO) MarshalJSON() ([]byte, error) {
	type alias ShieldHealOverTimeEffectDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "ShieldHealOverTimeEffectDAO",
		alias:              alias(v),
	})
}
