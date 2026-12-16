package battle

import (
	"encoding/json"
)

type ResetAutoUseRuleEffectDAO struct {
	LogicEffectDAOBase
	TargetFormIndex          int32     `json:"TargetFormIndex"`
	TargetSkillSlot          SkillSlot `json:"TargetSkillSlot"`
	ResetIsUseSkillOk        bool      `json:"ResetIsUseSkillOk"`
	ResetCurrentTriggerCount bool      `json:"ResetCurrentTriggerCount"`
	ResetCondition           bool      `json:"ResetCondition"`
}

func (*ResetAutoUseRuleEffectDAO) isLogicEffectDAO() {}

func (v ResetAutoUseRuleEffectDAO) MarshalJSON() ([]byte, error) {
	type alias ResetAutoUseRuleEffectDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "ResetAutoUseRuleEffectDAO",
		alias:              alias(v),
	})
}
