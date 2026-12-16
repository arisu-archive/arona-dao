package battle

import (
	"encoding/json"

	"github.com/arisu-archive/arona-flatbuffers/go/flatdata"
)

type AccumulateDamageEffectDAO struct {
	LogicEffectDAOBase
	IsOverrideBulletType              bool                 `json:"IsOverrideBulletType"`
	BulletType                        flatdata.BulletType  `json:"BulletType"`
	CriticalCheck                     DamageCriticalType   `json:"CriticalCheck"`
	CanEvade                          bool                 `json:"CanEvade"`
	ApplyBulletType                   bool                 `json:"ApplyBulletType"`
	ApplyDefense                      bool                 `json:"ApplyDefense"`
	ApplyDamageRatio                  DamageRatioApplyType `json:"ApplyDamageRatio"`
	ApplyDamageRatio2                 DamageRatioApplyType `json:"ApplyDamageRatio2"`
	DefensePenetrationRate            int64                `json:"DefensePenetrationRate"`
	IgnoreShield                      bool                 `json:"IgnoreShield"`
	DoNotKillTarget                   bool                 `json:"DoNotKillTarget"`
	ApplyStability                    bool                 `json:"ApplyStability"`
	ApplyTerrainAdaptationDamage      bool                 `json:"ApplyTerrainAdaptationDamage"`
	ApplyExDamagedRatio               bool                 `json:"ApplyExDamagedRatio"`
	ForceFloaterHide                  bool                 `json:"ForceFloaterHide"`
	ApplyEnhanceExDamageRate          bool                 `json:"ApplyEnhanceExDamageRate"`
	ApplyEnhanceBasicsDamageRate      bool                 `json:"ApplyEnhanceBasicsDamageRate"`
	OverrideSkillType                 SkillType            `json:"OverrideSkillType"`
	OverrideSkillDamageType           SkillType            `json:"OverrideSkillDamageType"`
	ApplyEnhanceWeakDamageRate        bool                 `json:"ApplyEnhanceWeakDamageRate"`
	ApplyWeakDamagedRatio             bool                 `json:"ApplyWeakDamagedRatio"`
	ApplyEffectiveDamagedRatio        bool                 `json:"ApplyEffectiveDamagedRatio"`
	ApplyNormalDamagedRatio           bool                 `json:"ApplyNormalDamagedRatio"`
	ApplyResistDamagedRatio           bool                 `json:"ApplyResistDamagedRatio"`
	ApplyLevelFactor                  bool                 `json:"ApplyLevelFactor"`
	ApplyDamageRatioSynergyBulletType bool                 `json:"ApplyDamageRatioSynergyBulletType"`
	ApplyObstacleDamageRatio          bool                 `json:"ApplyObstacleDamageRatio"`
}

func (*AccumulateDamageEffectDAO) isLogicEffectDAO() {}

func (v AccumulateDamageEffectDAO) MarshalJSON() ([]byte, error) {
	type alias AccumulateDamageEffectDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "AccumulateDamageEffectDAO",
		alias:              alias(v),
	})
}
