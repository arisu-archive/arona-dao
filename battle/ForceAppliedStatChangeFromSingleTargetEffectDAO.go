package battle

import (
	"encoding/json"

	"github.com/arisu-archive/arona-flatbuffers/go/flatdata"
)

type ForceAppliedStatChangeFromSingleTargetEffectDAO struct {
	LogicEffectDAOBase
	CategoryCondition                  []flatdata.LogicEffectCategory `json:"CategoryCondition"`
	ApplySkillType                     []SkillType                    `json:"ApplySkillType"`
	CheckLogicEffectGroupId            *string                        `json:"CheckLogicEffectGroupId"`
	ShowTargetPortrait                 bool                           `json:"ShowTargetPortrait"`
	EndCondition                       flatdata.EndCondition          `json:"EndCondition"`
	EndConditionArgumentFirst          *string                        `json:"EndConditionArgumentFirst"`
	EndConditionArgumentSecond         *string                        `json:"EndConditionArgumentSecond"`
	Dispellable                        bool                           `json:"Dispellable"`
	UpdateStatChangeAlways             bool                           `json:"UpdateStatChangeAlways"`
	ApplyStatChangeLayer               bool                           `json:"ApplyStatChangeLayer"`
	ShowForceAppliedEffectSkillVisual  bool                           `json:"ShowForceAppliedEffectSkillVisual"`
	ShowForceAppliedEffectCommonVisual bool                           `json:"ShowForceAppliedEffectCommonVisual"`
	AppliedFromSummoner                bool                           `json:"AppliedFromSummoner"`
	CheckTargetSide                    ForceApplyCheckTargetSide      `json:"CheckTargetSide"`
}

func (*ForceAppliedStatChangeFromSingleTargetEffectDAO) isLogicEffectDAO() {}

func (v ForceAppliedStatChangeFromSingleTargetEffectDAO) MarshalJSON() ([]byte, error) {
	type alias ForceAppliedStatChangeFromSingleTargetEffectDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "ForceAppliedStatChangeFromSingleTargetEffectDAO",
		alias:              alias(v),
	})
}
