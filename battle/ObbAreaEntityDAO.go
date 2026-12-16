package battle

import (
	"encoding/json"
)

type ObbAreaEntityDAO struct {
	AreaEntityDAOBase
	Width       int64   `json:"Width"`
	Height      int64   `json:"Height"`
	AngleOffset float32 `json:"AngleOffset"`
}

func (*ObbAreaEntityDAO) isAreaEntityDAO() {}

func (*ObbAreaEntityDAO) isSkillEntityDAO() {}

func (v ObbAreaEntityDAO) MarshalJSON() ([]byte, error) {
	type alias ObbAreaEntityDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "ObbAreaEntityDAO",
		alias:              alias(v),
	})
}
