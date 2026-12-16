package battle

import (
	"encoding/json"
)

type CircleAuraEntityDAO struct {
	AuraEntityDAOBase
	BarrierTransferAbilities []SkillAbilityDAO `json:"BarrierTransferAbilities"`
	Radius                   int64             `json:"Radius"`
}

func (*CircleAuraEntityDAO) isAuraEntityDAO() {}

func (*CircleAuraEntityDAO) isSkillEntityDAO() {}

func (v CircleAuraEntityDAO) MarshalJSON() ([]byte, error) {
	type alias CircleAuraEntityDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "CircleAuraEntityDAO",
		alias:              alias(v),
	})
}
