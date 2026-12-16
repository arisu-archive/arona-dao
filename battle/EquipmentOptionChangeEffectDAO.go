package battle

import (
	"encoding/json"

	"github.com/arisu-archive/arona-flatbuffers/go/flatdata"
)

type EquipmentOptionChangeEffectDAO struct {
	LogicEffectDAOBase
	StatType    flatdata.EquipmentOptionType `json:"StatType"`
	EvalType    StatEvalType                 `json:"EvalType"`
	Amount      int64                        `json:"Amount"`
	Duration    int32                        `json:"Duration"`
	Dispellable bool                         `json:"Dispellable"`
}

func (*EquipmentOptionChangeEffectDAO) isLogicEffectDAO() {}

func (v EquipmentOptionChangeEffectDAO) MarshalJSON() ([]byte, error) {
	type alias EquipmentOptionChangeEffectDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "EquipmentOptionChangeEffectDAO",
		alias:              alias(v),
	})
}
