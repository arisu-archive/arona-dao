package battle

import (
	"encoding/json"
)

type BundledTimelineActionDAO struct {
	TimelineSkillActionBaseDAOBase
	BundledMainEntityDatas   []SkillEntityDAO `json:"BundledMainEntityDatas"`
	AllowDuplicateMainTarget bool             `json:"AllowDuplicateMainTarget"`
}

func (*BundledTimelineActionDAO) isNewSkillActionDAO() {}

func (*BundledTimelineActionDAO) isSkillLogicDAO() {}

func (*BundledTimelineActionDAO) isTimelineSkillActionBaseDAO() {}

func (v BundledTimelineActionDAO) MarshalJSON() ([]byte, error) {
	type alias BundledTimelineActionDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "BundledTimelineActionDAO",
		alias:              alias(v),
	})
}
