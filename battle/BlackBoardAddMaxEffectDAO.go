package battle

import (
	"encoding/json"
)

type BlackBoardAddMaxEffectDAO struct {
	LogicEffectDAOBase
	BlackBoardKey     *string           `json:"BlackBoardKey"`
	BlackBoardKeyType BlackboardKeyType `json:"BlackBoardKeyType"`
	AddValue          int64             `json:"AddValue"`
}

func (*BlackBoardAddMaxEffectDAO) isLogicEffectDAO() {}

func (v BlackBoardAddMaxEffectDAO) MarshalJSON() ([]byte, error) {
	type alias BlackBoardAddMaxEffectDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "BlackBoardAddMaxEffectDAO",
		alias:              alias(v),
	})
}
