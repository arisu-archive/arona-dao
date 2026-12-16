package battle

import (
	"encoding/json"

	"github.com/arisu-archive/arona-flatbuffers/go/flatdata"
)

type TargetSlotExSkillCostOverrideEffectDAO struct {
	LogicEffectDAOBase
	Dispellable                bool                  `json:"Dispellable"`
	TargetExSkillSlot          []SkillSlot           `json:"TargetExSkillSlot"`
	BaseAmount                 int32                 `json:"BaseAmount"`
	EndCondition               flatdata.EndCondition `json:"EndCondition"`
	EndConditionArgumentFirst  *string               `json:"EndConditionArgumentFirst"`
	EndConditionArgumentSecond *string               `json:"EndConditionArgumentSecond"`
}

func (*TargetSlotExSkillCostOverrideEffectDAO) isLogicEffectDAO() {}

func (v TargetSlotExSkillCostOverrideEffectDAO) MarshalJSON() ([]byte, error) {
	type alias TargetSlotExSkillCostOverrideEffectDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "TargetSlotExSkillCostOverrideEffectDAO",
		alias:              alias(v),
	})
}
