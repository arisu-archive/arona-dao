package battle

import (
	"encoding/json"
)

type ObbAuraEntityDAO struct {
	AuraEntityDAOBase
	Width       int64 `json:"Width"`
	Height      int64 `json:"Height"`
	AngleOffset int64 `json:"AngleOffset"`
}

func (*ObbAuraEntityDAO) isAuraEntityDAO() {}

func (*ObbAuraEntityDAO) isSkillEntityDAO() {}

func (v ObbAuraEntityDAO) MarshalJSON() ([]byte, error) {
	type alias ObbAuraEntityDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "ObbAuraEntityDAO",
		alias:              alias(v),
	})
}
