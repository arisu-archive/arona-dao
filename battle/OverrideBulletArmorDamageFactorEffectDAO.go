package battle

import (
	"encoding/json"

	"github.com/arisu-archive/arona-flatbuffers/go/flatdata"
)

type OverrideBulletArmorDamageFactorEffectDAO struct {
	LogicEffectDAOBase
	CheckBulletType      flatdata.BulletType      `json:"CheckBulletType"`
	CheckArmorType       flatdata.ArmorType       `json:"CheckArmorType"`
	DamageRate           int64                    `json:"DamageRate"`
	DamageAttribute      flatdata.DamageAttribute `json:"DamageAttribute"`
	ShowHighlightFloater bool                     `json:"ShowHighlightFloater"`
	MinDamageRate        int64                    `json:"MinDamageRate"`
	MaxDamageRate        int64                    `json:"MaxDamageRate"`
	EndCondition         flatdata.EndCondition    `json:"EndCondition"`
	EndConditionArgument *string                  `json:"EndConditionArgument"`
	Dispellable          bool                     `json:"Dispellable"`
}

func (*OverrideBulletArmorDamageFactorEffectDAO) isLogicEffectDAO() {}

func (v OverrideBulletArmorDamageFactorEffectDAO) MarshalJSON() ([]byte, error) {
	type alias OverrideBulletArmorDamageFactorEffectDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "OverrideBulletArmorDamageFactorEffectDAO",
		alias:              alias(v),
	})
}
