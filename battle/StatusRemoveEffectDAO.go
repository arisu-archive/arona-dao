package battle

import (
	"encoding/json"
)

type StatusRemoveEffectDAO struct {
	LogicEffectDAOBase
	TargetStatus HeroStatus `json:"TargetStatus"`
}

func (*StatusRemoveEffectDAO) isLogicEffectDAO() {}

func (v StatusRemoveEffectDAO) MarshalJSON() ([]byte, error) {
	type alias StatusRemoveEffectDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "StatusRemoveEffectDAO",
		alias:              alias(v),
	})
}
