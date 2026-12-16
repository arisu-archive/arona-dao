package battle

import (
	"encoding/json"

	"github.com/arisu-archive/arona-flatbuffers/go/flatdata"
)

type DispelEffectDAO struct {
	LogicEffectDAOBase
	DispelTarget flatdata.LogicEffectCategory `json:"DispelTarget"`
	DispelCount  int32                        `json:"DispelCount"`
}

func (*DispelEffectDAO) isLogicEffectDAO() {}

func (v DispelEffectDAO) MarshalJSON() ([]byte, error) {
	type alias DispelEffectDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "DispelEffectDAO",
		alias:              alias(v),
	})
}
