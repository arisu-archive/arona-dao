package battle

import (
	"encoding/json"

	"github.com/arisu-archive/arona-flatbuffers/go/flatdata"
)

type ShieldHealEffectDAO struct {
	LogicEffectDAOBase
	Amount           int64             `json:"Amount"`
	BonusSource      flatdata.StatType `json:"BonusSource"`
	BonusRate        int64             `json:"BonusRate"`
	ShieldId         *string           `json:"ShieldId"`
	ForceFloaterHide bool              `json:"ForceFloaterHide"`
}

func (*ShieldHealEffectDAO) isLogicEffectDAO() {}

func (v ShieldHealEffectDAO) MarshalJSON() ([]byte, error) {
	type alias ShieldHealEffectDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "ShieldHealEffectDAO",
		alias:              alias(v),
	})
}
