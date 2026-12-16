package battle

import (
	"encoding/json"
)

type SkillCardCopyTargetEffectDAO struct {
	LogicEffectDAOBase
	Duration                                      int64                     `json:"Duration"`
	EndCondition                                  SkillCardCopyEndCondition `json:"EndCondition"`
	EndConditionArgument                          *string                   `json:"EndConditionArgument"`
	Dispellable                                   bool                      `json:"Dispellable"`
	ChangeSkillCardToCCToCasterLogicEffectGroupId *string                   `json:"ChangeSkillCardToCCToCasterLogicEffectGroupId"`
	ApplyLogicEffectGroupIdWhenTriggered          []*string                 `json:"ApplyLogicEffectGroupIdWhenTriggered"`
	DeductRedrawGaugeWhenOriginalCardInHand       bool                      `json:"DeductRedrawGaugeWhenOriginalCardInHand"`
}

func (*SkillCardCopyTargetEffectDAO) isLogicEffectDAO() {}

func (v SkillCardCopyTargetEffectDAO) MarshalJSON() ([]byte, error) {
	type alias SkillCardCopyTargetEffectDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "SkillCardCopyTargetEffectDAO",
		alias:              alias(v),
	})
}
