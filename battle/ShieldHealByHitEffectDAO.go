package battle

import (
	"encoding/json"

	"github.com/arisu-archive/arona-flatbuffers/go/flatdata"
)

type ShieldHealByHitEffectDAO struct {
	LogicEffectDAOBase
	Amount                  int64                    `json:"Amount"`
	BonusSource             flatdata.StatType        `json:"BonusSource"`
	BonusRate               int64                    `json:"BonusRate"`
	Duration                int32                    `json:"Duration"`
	TriggerType             HealByHitTriggerType     `json:"TriggerType"`
	IsDispellable           bool                     `json:"IsDispellable"`
	RemoveCondition         HealByHitRemoveCondition `json:"RemoveCondition"`
	RemoveConditionArgument int32                    `json:"RemoveConditionArgument"`
	TriggerArgument         *string                  `json:"TriggerArgument"`
	AddTriggerValueRate     int64                    `json:"AddTriggerValueRate"`
	ShieldId                *string                  `json:"ShieldId"`
	ForceFloaterHide        bool                     `json:"ForceFloaterHide"`
}

func (*ShieldHealByHitEffectDAO) isLogicEffectDAO() {}

func (v ShieldHealByHitEffectDAO) MarshalJSON() ([]byte, error) {
	type alias ShieldHealByHitEffectDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "ShieldHealByHitEffectDAO",
		alias:              alias(v),
	})
}
