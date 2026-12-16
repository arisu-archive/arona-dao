package battle

import (
	"encoding/json"
)

type FanAreaEntityDAOBase struct {
	AreaEntityDAOBase
	Radius      int64   `json:"Radius"`
	Degree      int32   `json:"Degree"`
	AngleOffset float32 `json:"AngleOffset"`
}

type FanAreaEntityDAO struct {
	FanAreaEntityDAOBase
}

func (*FanAreaEntityDAO) isAreaEntityDAO() {}

func (*FanAreaEntityDAO) isSkillEntityDAO() {}

func (v FanAreaEntityDAO) MarshalJSON() ([]byte, error) {
	type alias FanAreaEntityDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "FanAreaEntityDAO",
		alias:              alias(v),
	})
}
