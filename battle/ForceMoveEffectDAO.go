package battle

import (
	"encoding/json"
)

type ForceMoveEffectDAO struct {
	LogicEffectDAOBase
	Duration      int32          `json:"Duration"`
	Distance      int64          `json:"Distance"`
	DirectionType ForceMoveType  `json:"DirectionType"`
	Transition    TransitionType `json:"Transition"`
}

func (*ForceMoveEffectDAO) isLogicEffectDAO() {}

func (v ForceMoveEffectDAO) MarshalJSON() ([]byte, error) {
	type alias ForceMoveEffectDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "ForceMoveEffectDAO",
		alias:              alias(v),
	})
}
