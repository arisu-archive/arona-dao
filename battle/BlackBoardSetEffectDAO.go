package battle

import (
	"encoding/json"
)

type BlackBoardSetEffectDAO struct {
	LogicEffectDAOBase
	BlackBoardKey     *string           `json:"BlackBoardKey"`
	BlackBoardKeyType BlackboardKeyType `json:"BlackBoardKeyType"`
	SetValue          int64             `json:"SetValue"`
	SetMin            int64             `json:"SetMin"`
	SetMax            int64             `json:"SetMax"`
}

func (*BlackBoardSetEffectDAO) isLogicEffectDAO() {}

func (v BlackBoardSetEffectDAO) MarshalJSON() ([]byte, error) {
	type alias BlackBoardSetEffectDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "BlackBoardSetEffectDAO",
		alias:              alias(v),
	})
}
