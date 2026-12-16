package battle

import (
	"encoding/json"

	"github.com/arisu-archive/arona-flatbuffers/go/flatdata"
)

type BattleUIControlEffectDAO struct {
	LogicEffectDAOBase
	TargetUI flatdata.BattleUIPart `json:"TargetUI"`
	KeyList  *string               `json:"KeyList"`
	ValList  *string               `json:"ValList"`
}

func (*BattleUIControlEffectDAO) isLogicEffectDAO() {}

func (v BattleUIControlEffectDAO) MarshalJSON() ([]byte, error) {
	type alias BattleUIControlEffectDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "BattleUIControlEffectDAO",
		alias:              alias(v),
	})
}
