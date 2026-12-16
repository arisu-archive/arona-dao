package battle

import (
	"encoding/json"

	"github.com/arisu-archive/arona-flatbuffers/go/flatdata"
)

type HealEffectDAO struct {
	LogicEffectDAOBase
	Amount                    int64             `json:"Amount"`
	BonusSource               flatdata.StatType `json:"BonusSource"`
	BonusRate                 int64             `json:"BonusRate"`
	ExtraStatSource           ExtraStatType     `json:"ExtraStatSource"`
	ExtraStatRate             int64             `json:"ExtraStatRate"`
	ChangeRateByCost          *string           `json:"ChangeRateByCost"`
	ForceFloaterHide          bool              `json:"ForceFloaterHide"`
	ApplyHealRate             bool              `json:"ApplyHealRate"`
	ApplyHealRateByArmorType  bool              `json:"ApplyHealRateByArmorType"`
	ApplyHealRateByBulletType bool              `json:"ApplyHealRateByBulletType"`
}

func (*HealEffectDAO) isLogicEffectDAO() {}

func (v HealEffectDAO) MarshalJSON() ([]byte, error) {
	type alias HealEffectDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "HealEffectDAO",
		alias:              alias(v),
	})
}
