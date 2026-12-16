package battle

import (
	"encoding/json"

	"github.com/arisu-archive/arona-flatbuffers/go/flatdata"
)

type ConfrontationGaugeRecoverEffectDAO struct {
	LogicEffectDAOBase
	Amount      int64             `json:"Amount"`
	BonusSource flatdata.StatType `json:"BonusSource"`
	BonusRate   int64             `json:"BonusRate"`
}

func (*ConfrontationGaugeRecoverEffectDAO) isLogicEffectDAO() {}

func (v ConfrontationGaugeRecoverEffectDAO) MarshalJSON() ([]byte, error) {
	type alias ConfrontationGaugeRecoverEffectDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "ConfrontationGaugeRecoverEffectDAO",
		alias:              alias(v),
	})
}
