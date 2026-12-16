package battle

import (
	"encoding/json"

	"github.com/arisu-archive/arona-flatbuffers/go/flatdata"
)

type KnockbackEffectDAO struct {
	LogicEffectDAOBase
	MoveDuration       int64                       `json:"MoveDuration"`
	MoveDistance       int64                       `json:"MoveDistance"`
	KnockbackDirection flatdata.KnockbackDirection `json:"KnockbackDirection"`
}

func (*KnockbackEffectDAO) isLogicEffectDAO() {}

func (v KnockbackEffectDAO) MarshalJSON() ([]byte, error) {
	type alias KnockbackEffectDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "KnockbackEffectDAO",
		alias:              alias(v),
	})
}
