package battle

import (
	"encoding/json"
)

type BlackBoardAddEffectDAO struct {
	LogicEffectDAOBase
	BlackBoardKey     *string           `json:"BlackBoardKey"`
	BlackBoardKeyType BlackboardKeyType `json:"BlackBoardKeyType"`
	AddValue          int64             `json:"AddValue"`
}

func (*BlackBoardAddEffectDAO) isLogicEffectDAO() {}

func (v BlackBoardAddEffectDAO) MarshalJSON() ([]byte, error) {
	type alias BlackBoardAddEffectDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "BlackBoardAddEffectDAO",
		alias:              alias(v),
	})
}
