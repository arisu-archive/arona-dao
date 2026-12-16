package battle

import (
	"encoding/json"
)

type FormConversionEffectDAO struct {
	LogicEffectDAOBase
	FormConversionEndCondition      LogicEffectEndCondition `json:"FormConversionEndCondition"`
	EndConditionArgument            int32                   `json:"EndConditionArgument"`
	FormIndex                       int32                   `json:"FormIndex"`
	NormalAttackIndex               int32                   `json:"NormalAttackIndex"`
	PublicSkillIndex                int32                   `json:"PublicSkillIndex"`
	Dispellable                     bool                    `json:"Dispellable"`
	ReleaseFormConversionRequired   bool                    `json:"ReleaseFormConversionRequired"`
	ReleaseFormConversionDuration   int32                   `json:"ReleaseFormConversionDuration"`
	DisableUseSkill                 bool                    `json:"DisableUseSkill"`
	ExSkillCardRedrawInHand         bool                    `json:"ExSkillCardRedrawInHand"`
	AffectUIGaugeType               bool                    `json:"AffectUIGaugeType"`
	UseImmediateFormReleaseOnDispel bool                    `json:"UseImmediateFormReleaseOnDispel"`
}

func (*FormConversionEffectDAO) isLogicEffectDAO() {}

func (v FormConversionEffectDAO) MarshalJSON() ([]byte, error) {
	type alias FormConversionEffectDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "FormConversionEffectDAO",
		alias:              alias(v),
	})
}
