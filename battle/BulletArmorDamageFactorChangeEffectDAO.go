package battle

import (
	"encoding/json"

	"github.com/arisu-archive/arona-flatbuffers/go/flatdata"
)

type BulletArmorDamageFactorChangeEffectDAO struct {
	LogicEffectDAOBase
	BulletType           flatdata.BulletType     `json:"BulletType"`
	AddDamageRate        int64                   `json:"AddDamageRate"`
	MultiplyDamageRate   int64                   `json:"MultiplyDamageRate"`
	EndCondition         LogicEffectEndCondition `json:"EndCondition"`
	EndConditionArgument int32                   `json:"EndConditionArgument"`
	Dispellable          bool                    `json:"Dispellable"`
}

func (*BulletArmorDamageFactorChangeEffectDAO) isLogicEffectDAO() {}

func (v BulletArmorDamageFactorChangeEffectDAO) MarshalJSON() ([]byte, error) {
	type alias BulletArmorDamageFactorChangeEffectDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "BulletArmorDamageFactorChangeEffectDAO",
		alias:              alias(v),
	})
}
