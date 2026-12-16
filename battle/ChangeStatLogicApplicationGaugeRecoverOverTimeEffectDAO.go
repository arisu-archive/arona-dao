package battle

import (
	"encoding/json"

	"github.com/arisu-archive/arona-flatbuffers/go/flatdata"
)

type ChangeStatLogicApplicationGaugeRecoverOverTimeEffectDAO struct {
	LogicEffectDAOBase
	Amount          int64             `json:"Amount"`
	BonusSource     flatdata.StatType `json:"BonusSource"`
	BonusRate       int64             `json:"BonusRate"`
	ExtraStatSource ExtraStatType     `json:"ExtraStatSource"`
	ExtraStatRate   int64             `json:"ExtraStatRate"`
	Duration        int64             `json:"Duration"`
	Period          int64             `json:"Period"`
	IsDispellable   bool              `json:"IsDispellable"`
}

func (*ChangeStatLogicApplicationGaugeRecoverOverTimeEffectDAO) isLogicEffectDAO() {}

func (v ChangeStatLogicApplicationGaugeRecoverOverTimeEffectDAO) MarshalJSON() ([]byte, error) {
	type alias ChangeStatLogicApplicationGaugeRecoverOverTimeEffectDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "ChangeStatLogicApplicationGaugeRecoverOverTimeEffectDAO",
		alias:              alias(v),
	})
}
