package battle

import (
	"encoding/json"

	"github.com/arisu-archive/arona-flatbuffers/go/flatdata"
)

type OverrideBulletArmorDamageFactorWithLogicEffectEffectDAO struct {
	LogicEffectDAOBase
	CheckLogicEffectType      LogicEffectCheckType     `json:"CheckLogicEffectType"`
	CheckLogicEffectParameter *string                  `json:"CheckLogicEffectParameter"`
	DamageAttribute           flatdata.DamageAttribute `json:"DamageAttribute"`
	ShowHighlightFloater      bool                     `json:"ShowHighlightFloater"`
	EndCondition              flatdata.EndCondition    `json:"EndCondition"`
	EndConditionArgument      *string                  `json:"EndConditionArgument"`
	Dispellable               bool                     `json:"Dispellable"`
}

func (*OverrideBulletArmorDamageFactorWithLogicEffectEffectDAO) isLogicEffectDAO() {}

func (v OverrideBulletArmorDamageFactorWithLogicEffectEffectDAO) MarshalJSON() ([]byte, error) {
	type alias OverrideBulletArmorDamageFactorWithLogicEffectEffectDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "OverrideBulletArmorDamageFactorWithLogicEffectEffectDAO",
		alias:              alias(v),
	})
}
