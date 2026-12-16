package battle

import (
	"encoding/json"

	"github.com/arisu-archive/arona-flatbuffers/go/flatdata"
)

type HealOverTimeEffectDAO struct {
	LogicEffectDAOBase
	Amount                    int64             `json:"Amount"`
	BonusSource               flatdata.StatType `json:"BonusSource"`
	BonusRate                 int64             `json:"BonusRate"`
	ExtraStatSource           ExtraStatType     `json:"ExtraStatSource"`
	ExtraStatRate             int64             `json:"ExtraStatRate"`
	Duration                  int32             `json:"Duration"`
	Period                    int32             `json:"Period"`
	IsDispellable             bool              `json:"IsDispellable"`
	ChangeRateByCost          *string           `json:"ChangeRateByCost"`
	ApplyPeriodRate           int64             `json:"ApplyPeriodRate"`
	PeriodMaxHealRate         int64             `json:"PeriodMaxHealRate"`
	PeriodMinHealRate         int64             `json:"PeriodMinHealRate"`
	ForceFloaterHide          bool              `json:"ForceFloaterHide"`
	ApplyHealRate             bool              `json:"ApplyHealRate"`
	ApplyHealRateByArmorType  bool              `json:"ApplyHealRateByArmorType"`
	ApplyHealRateByBulletType bool              `json:"ApplyHealRateByBulletType"`
}

func (*HealOverTimeEffectDAO) isLogicEffectDAO() {}

func (v HealOverTimeEffectDAO) MarshalJSON() ([]byte, error) {
	type alias HealOverTimeEffectDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "HealOverTimeEffectDAO",
		alias:              alias(v),
	})
}
