package battle

import (
	"encoding/json"
)

type TimelineSkillActionDAO struct {
	TimelineSkillActionBaseDAOBase
}

func (*TimelineSkillActionDAO) isNewSkillActionDAO() {}

func (*TimelineSkillActionDAO) isSkillLogicDAO() {}

func (*TimelineSkillActionDAO) isTimelineSkillActionBaseDAO() {}

func (v TimelineSkillActionDAO) MarshalJSON() ([]byte, error) {
	type alias TimelineSkillActionDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "TimelineSkillActionDAO",
		alias:              alias(v),
	})
}
