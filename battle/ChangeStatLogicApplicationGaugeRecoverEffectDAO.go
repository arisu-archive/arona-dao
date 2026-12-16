package battle

import (
	"encoding/json"

	"github.com/arisu-archive/arona-flatbuffers/go/flatdata"
)

type ChangeStatLogicApplicationGaugeRecoverEffectDAO struct {
	LogicEffectDAOBase
	Amount          int64             `json:"Amount"`
	BonusSource     flatdata.StatType `json:"BonusSource"`
	BonusRate       int64             `json:"BonusRate"`
	ExtraStatSource ExtraStatType     `json:"ExtraStatSource"`
	ExtraStatRate   int64             `json:"ExtraStatRate"`
}

func (*ChangeStatLogicApplicationGaugeRecoverEffectDAO) isLogicEffectDAO() {}

func (v ChangeStatLogicApplicationGaugeRecoverEffectDAO) MarshalJSON() ([]byte, error) {
	type alias ChangeStatLogicApplicationGaugeRecoverEffectDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "ChangeStatLogicApplicationGaugeRecoverEffectDAO",
		alias:              alias(v),
	})
}
