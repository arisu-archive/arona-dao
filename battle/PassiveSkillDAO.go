package battle

import (
	"encoding/json"
)

type PassiveSkillDAO struct {
	SkillLogicDAOBase
	Duration              int32                       `json:"Duration"`
	MaxTriggerCount       int32                       `json:"MaxTriggerCount"`
	CoolTimeNotTrigger    int64                       `json:"CoolTimeNotTrigger"`
	TryCount              int32                       `json:"TryCount"`
	ResetTryCountUseSkill bool                        `json:"ResetTryCountUseSkill"`
	TriggerCondition      *PassiveTriggerData         `json:"TriggerCondition"`
	TriggerSourceFindRule TargetFindRule              `json:"TriggerSourceFindRule"`
	SkillTargetType       PassiveSkillTargetType      `json:"SkillTargetType"`
	EntityTimeline        []*ExSkillEntityTimelineDAO `json:"EntityTimeline"`
}

func (*PassiveSkillDAO) isSkillLogicDAO() {}

func (v PassiveSkillDAO) MarshalJSON() ([]byte, error) {
	type alias PassiveSkillDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "PassiveSkillDAO",
		alias:              alias(v),
	})
}
