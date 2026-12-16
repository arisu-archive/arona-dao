package battle

import (
	"encoding/json"
)

type CircleAreaEntityDAO struct {
	AreaEntityDAOBase
	Radius int64 `json:"Radius"`
}

func (*CircleAreaEntityDAO) isAreaEntityDAO() {}

func (*CircleAreaEntityDAO) isSkillEntityDAO() {}

func (v CircleAreaEntityDAO) MarshalJSON() ([]byte, error) {
	type alias CircleAreaEntityDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "CircleAreaEntityDAO",
		alias:              alias(v),
	})
}
