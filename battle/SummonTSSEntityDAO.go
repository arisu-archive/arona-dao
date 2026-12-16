package battle

import (
	"encoding/json"
)

type SummonTSSEntityDAO struct {
	SkillEntityDAOBase
}

func (*SummonTSSEntityDAO) isSkillEntityDAO() {}

func (v SummonTSSEntityDAO) MarshalJSON() ([]byte, error) {
	type alias SummonTSSEntityDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "SummonTSSEntityDAO",
		alias:              alias(v),
	})
}
