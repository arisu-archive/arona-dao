package battle

import (
	"encoding/json"
)

type ModifySkillEffectDAO struct {
	LogicEffectDAOBase
	TargetProperty SkillProperty `json:"TargetProperty"`
	EvalType       StatEvalType  `json:"EvalType"`
	ApplySlots     []SkillSlot   `json:"ApplySlots"`
	Amount         int64         `json:"Amount"`
	Duration       int32         `json:"Duration"`
	Dispellable    bool          `json:"Dispellable"`
}

func (*ModifySkillEffectDAO) isLogicEffectDAO() {}

func (v ModifySkillEffectDAO) MarshalJSON() ([]byte, error) {
	type alias ModifySkillEffectDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "ModifySkillEffectDAO",
		alias:              alias(v),
	})
}
