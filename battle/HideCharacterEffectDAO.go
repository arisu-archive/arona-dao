package battle

import (
	"encoding/json"

	"github.com/arisu-archive/arona-flatbuffers/go/flatdata"
)

type HideCharacterEffectDAO struct {
	LogicEffectDAOBase
	EndCondition         flatdata.EndCondition `json:"EndCondition"`
	EndConditionArgument int32                 `json:"EndConditionArgument"`
	IsDispellable        bool                  `json:"IsDispellable"`
}

func (*HideCharacterEffectDAO) isLogicEffectDAO() {}

func (v HideCharacterEffectDAO) MarshalJSON() ([]byte, error) {
	type alias HideCharacterEffectDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "HideCharacterEffectDAO",
		alias:              alias(v),
	})
}
