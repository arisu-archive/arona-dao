package battle

import (
	"encoding/json"

	"github.com/arisu-archive/arona-flatbuffers/go/flatdata"
)

type ConfrontationGaugeRecoverOverTimeEffectDAO struct {
	LogicEffectDAOBase
	Amount        int64             `json:"Amount"`
	BonusSource   flatdata.StatType `json:"BonusSource"`
	BonusRate     int64             `json:"BonusRate"`
	Duration      int32             `json:"Duration"`
	Period        int32             `json:"Period"`
	IsDispellable bool              `json:"IsDispellable"`
}

func (*ConfrontationGaugeRecoverOverTimeEffectDAO) isLogicEffectDAO() {}

func (v ConfrontationGaugeRecoverOverTimeEffectDAO) MarshalJSON() ([]byte, error) {
	type alias ConfrontationGaugeRecoverOverTimeEffectDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "ConfrontationGaugeRecoverOverTimeEffectDAO",
		alias:              alias(v),
	})
}
