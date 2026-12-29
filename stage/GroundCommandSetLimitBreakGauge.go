package stage

import (
	"encoding/json"
)

type GroundCommandSetLimitBreakGauge struct {
	GroundCommandBase
	UIPath                     *string                    `json:"UIPath"`
	PrefabPath                 *string                    `json:"PrefabPath"`
	NotUseDefaultSkillSlotUI   bool                       `json:"NotUseDefaultSkillSlotUI"`
	MaxGauge                   int64                      `json:"MaxGauge"`
	DefaultGauge               int64                      `json:"DefaultGauge"`
	GainRules                  []*LimitGaugeGainRule      `json:"GainRules"`
	CharacterId                int64                      `json:"characterId"`
	CharacterLevel             int32                      `json:"characterLevel"`
	CharacterGrade             int32                      `json:"characterGrade"`
	LimitBreakSkills           []*LimitBreakSkillDataInfo `json:"LimitBreakSkills"`
	LockRules                  []*LimitGaugeLockRule      `json:"LockRules"`
	AdditionalUIDataParameters []*AdditioinalUIParameter  `json:"AdditionalUIDataParameters"`
	AdditionalUIDecoParameters []*AdditioinalUIParameter  `json:"AdditionalUIDecoParameters"`
}

func (*GroundCommandSetLimitBreakGauge) isGroundCommand() {}

func (v GroundCommandSetLimitBreakGauge) MarshalJSON() ([]byte, error) {
	type alias GroundCommandSetLimitBreakGauge
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "GroundCommandSetLimitBreakGauge",
		alias:              alias(v),
	})
}
