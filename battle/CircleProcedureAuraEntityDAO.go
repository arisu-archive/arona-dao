package battle

import (
	"encoding/json"
)

type CircleProcedureAuraEntityDAO struct {
	AuraEntityDAOBase
	BarrierTransferAbilities []SkillAbilityDAO  `json:"BarrierTransferAbilities"`
	Radius                   int64              `json:"Radius"`
	ProcedureList            []AuraProcedureDAO `json:"ProcedureList"`
}

func (*CircleProcedureAuraEntityDAO) isAuraEntityDAO() {}

func (*CircleProcedureAuraEntityDAO) isSkillEntityDAO() {}

func (v CircleProcedureAuraEntityDAO) MarshalJSON() ([]byte, error) {
	type alias CircleProcedureAuraEntityDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "CircleProcedureAuraEntityDAO",
		alias:              alias(v),
	})
}
