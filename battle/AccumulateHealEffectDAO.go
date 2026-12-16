package battle

import (
	"encoding/json"
)

type AccumulateHealEffectDAO struct {
	LogicEffectDAOBase
	ForceFloaterHide          bool `json:"ForceFloaterHide"`
	ApplyHealRate             bool `json:"ApplyHealRate"`
	ApplyHealRateByArmorType  bool `json:"ApplyHealRateByArmorType"`
	ApplyHealRateByBulletType bool `json:"ApplyHealRateByBulletType"`
}

func (*AccumulateHealEffectDAO) isLogicEffectDAO() {}

func (v AccumulateHealEffectDAO) MarshalJSON() ([]byte, error) {
	type alias AccumulateHealEffectDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "AccumulateHealEffectDAO",
		alias:              alias(v),
	})
}
