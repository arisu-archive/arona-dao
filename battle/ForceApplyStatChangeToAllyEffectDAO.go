package battle

import (
	"encoding/json"

	"github.com/arisu-archive/arona-flatbuffers/go/flatdata"
)

type ForceApplyStatChangeToAllyEffectDAO struct {
	LogicEffectDAOBase
	Range                              int64                        `json:"Range"`
	CategoryCondition                  flatdata.LogicEffectCategory `json:"CategoryCondition"`
	EndCondition                       flatdata.EndCondition        `json:"EndCondition"`
	EndConditionArgumentFirst          *string                      `json:"EndConditionArgumentFirst"`
	EndConditionArgumentSecond         *string                      `json:"EndConditionArgumentSecond"`
	Dispellable                        bool                         `json:"Dispellable"`
	UpdateStatChangeAlways             bool                         `json:"UpdateStatChangeAlways"`
	ApplyStatChangeLayer               bool                         `json:"ApplyStatChangeLayer"`
	ShowForceAppliedEffectSkillVisual  bool                         `json:"ShowForceAppliedEffectSkillVisual"`
	ShowForceAppliedEffectCommonVisual bool                         `json:"ShowForceAppliedEffectCommonVisual"`
}

func (*ForceApplyStatChangeToAllyEffectDAO) isLogicEffectDAO() {}

func (v ForceApplyStatChangeToAllyEffectDAO) MarshalJSON() ([]byte, error) {
	type alias ForceApplyStatChangeToAllyEffectDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "ForceApplyStatChangeToAllyEffectDAO",
		alias:              alias(v),
	})
}
