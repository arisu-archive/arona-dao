package battle

import (
	"encoding/json"

	"github.com/arisu-archive/arona-flatbuffers/go/flatdata"
)

type ExSkillCardRedrawGaugeEffectDAO struct {
	LogicEffectDAOBase
	TargetSide                      TargetSideId                `json:"TargetSide"`
	GaugeChargeCondition            GaugeChargeConditionType    `json:"GaugeChargeCondition"`
	ConditionParameter              *string                     `json:"ConditionParameter"`
	TryCount                        int64                       `json:"TryCount"`
	ChargeValue                     int64                       `json:"ChargeValue"`
	InitialGaugeValue               int64                       `json:"InitialGaugeValue"`
	MaxGaugeValue                   int64                       `json:"MaxGaugeValue"`
	InitialRedrawStackCount         int64                       `json:"InitialRedrawStackCount"`
	MaxRedrawStackCount             int64                       `json:"MaxRedrawStackCount"`
	MaxRedrawTriggerCount           int64                       `json:"MaxRedrawTriggerCount"`
	IsShowUI                        bool                        `json:"IsShowUI"`
	ApplyLogicEffectGroupIdGetStack *string                     `json:"ApplyLogicEffectGroupIdGetStack"`
	IsNPC                           bool                        `json:"IsNPC"`
	TacticEntityType                []flatdata.TacticEntityType `json:"TacticEntityType"`
	TargetExSkillSlot               []SkillSlot                 `json:"TargetExSkillSlot"`
}

func (*ExSkillCardRedrawGaugeEffectDAO) isLogicEffectDAO() {}

func (v ExSkillCardRedrawGaugeEffectDAO) MarshalJSON() ([]byte, error) {
	type alias ExSkillCardRedrawGaugeEffectDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "ExSkillCardRedrawGaugeEffectDAO",
		alias:              alias(v),
	})
}
