package battle

import (
	"encoding/json"
)

type ObbProcedureAuraEntityDAO struct {
	AuraEntityDAOBase
	Width         int64              `json:"Width"`
	Height        int64              `json:"Height"`
	AngleOffset   int64              `json:"AngleOffset"`
	ProcedureList []AuraProcedureDAO `json:"ProcedureList"`
}

func (*ObbProcedureAuraEntityDAO) isAuraEntityDAO() {}

func (*ObbProcedureAuraEntityDAO) isSkillEntityDAO() {}

func (v ObbProcedureAuraEntityDAO) MarshalJSON() ([]byte, error) {
	type alias ObbProcedureAuraEntityDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "ObbProcedureAuraEntityDAO",
		alias:              alias(v),
	})
}
