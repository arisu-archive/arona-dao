package battle

import (
	"encoding/json"

	"github.com/arisu-archive/arona-flatbuffers/go/flatdata"
)

type HealByHitEffectDAO struct {
	LogicEffectDAOBase
	Amount                    int64                    `json:"Amount"`
	BonusSource               flatdata.StatType        `json:"BonusSource"`
	BonusRate                 int64                    `json:"BonusRate"`
	Duration                  int32                    `json:"Duration"`
	TriggerType               HealByHitTriggerType     `json:"TriggerType"`
	ExtraStatSource           ExtraStatType            `json:"ExtraStatSource"`
	ExtraStatRate             int64                    `json:"ExtraStatRate"`
	IsDispellable             bool                     `json:"IsDispellable"`
	RemoveCondition           HealByHitRemoveCondition `json:"RemoveCondition"`
	RemoveConditionArgument   int32                    `json:"RemoveConditionArgument"`
	TriggerArgument           *string                  `json:"TriggerArgument"`
	AddTriggerValueRate       int64                    `json:"AddTriggerValueRate"`
	ForceFloaterHide          bool                     `json:"ForceFloaterHide"`
	ApplyHealRate             bool                     `json:"ApplyHealRate"`
	ApplyHealRateByArmorType  bool                     `json:"ApplyHealRateByArmorType"`
	ApplyHealRateByBulletType bool                     `json:"ApplyHealRateByBulletType"`
}

func (*HealByHitEffectDAO) isLogicEffectDAO() {}

func (v HealByHitEffectDAO) MarshalJSON() ([]byte, error) {
	type alias HealByHitEffectDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "HealByHitEffectDAO",
		alias:              alias(v),
	})
}
