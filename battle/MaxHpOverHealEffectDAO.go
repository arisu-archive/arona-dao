package battle

import (
	"encoding/json"

	"github.com/arisu-archive/arona-flatbuffers/go/flatdata"
)

type MaxHpOverHealEffectDAO struct {
	LogicEffectDAOBase
	Amount                            int64             `json:"Amount"`
	BonusSource                       flatdata.StatType `json:"BonusSource"`
	BonusRate                         int64             `json:"BonusRate"`
	ExtraStatSource                   ExtraStatType     `json:"ExtraStatSource"`
	ExtraStatRate                     int64             `json:"ExtraStatRate"`
	ChangeRateByCost                  *string           `json:"ChangeRateByCost"`
	ForceFloaterHide                  bool              `json:"ForceFloaterHide"`
	ApplyHealRate                     bool              `json:"ApplyHealRate"`
	ApplyHealRateByArmorType          bool              `json:"ApplyHealRateByArmorType"`
	ApplyHealRateByBulletType         bool              `json:"ApplyHealRateByBulletType"`
	TemporaryHpDuration               int32             `json:"TemporaryHpDuration"`
	TemporaryHpDispellable            bool              `json:"TemporaryHpDispellable"`
	TemporaryHpLimitRateByTargetMaxHp int64             `json:"TemporaryHpLimitRateByTargetMaxHp"`
	TemporaryHpBaseAmount             int32             `json:"TemporaryHpBaseAmount"`
	TemporaryHpByOverHealRate         int64             `json:"TemporaryHpByOverHealRate"`
	TemporaryHpReducePeriod           int32             `json:"TemporaryHpReducePeriod"`
	TemporaryHpReduceBaseAmount       int32             `json:"TemporaryHpReduceBaseAmount"`
	TemporaryHpReduceByHealAmountRate int64             `json:"TemporaryHpReduceByHealAmountRate"`
}

func (*MaxHpOverHealEffectDAO) isLogicEffectDAO() {}

func (v MaxHpOverHealEffectDAO) MarshalJSON() ([]byte, error) {
	type alias MaxHpOverHealEffectDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "MaxHpOverHealEffectDAO",
		alias:              alias(v),
	})
}
