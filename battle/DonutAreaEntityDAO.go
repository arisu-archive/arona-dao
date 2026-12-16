package battle

import (
	"encoding/json"
)

type DonutAreaEntityDAO struct {
	FanAreaEntityDAOBase
	ExcludeRadius int64 `json:"ExcludeRadius"`
}

func (*DonutAreaEntityDAO) isAreaEntityDAO() {}

func (*DonutAreaEntityDAO) isSkillEntityDAO() {}

func (v DonutAreaEntityDAO) MarshalJSON() ([]byte, error) {
	type alias DonutAreaEntityDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "DonutAreaEntityDAO",
		alias:              alias(v),
	})
}
