package battle

import (
	"encoding/json"

	"github.com/arisu-archive/arona-flatbuffers/go/flatdata"
)

type DamageEffectDAO struct {
	LogicEffectDAOBase
	CriticalCheck                     DamageCriticalType   `json:"CriticalCheck"`
	CanEvade                          bool                 `json:"CanEvade"`
	Amount                            int64                `json:"Amount"`
	BonusSourceFirst                  flatdata.StatType    `json:"BonusSourceFirst"`
	BonusRateFirst                    int64                `json:"BonusRateFirst"`
	LifeRecover                       int64                `json:"LifeRecover"`
	ApplyBulletType                   bool                 `json:"ApplyBulletType"`
	ApplyDefense                      bool                 `json:"ApplyDefense"`
	ApplyDamageRatio                  DamageRatioApplyType `json:"ApplyDamageRatio"`
	ApplyDamageRatio2                 DamageRatioApplyType `json:"ApplyDamageRatio2"`
	DefensePenetrationRate            int64                `json:"DefensePenetrationRate"`
	ChangeRateByCost                  *string              `json:"ChangeRateByCost"`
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

func (*DamageEffectDAO) isLogicEffectDAO() {}

func (v DamageEffectDAO) MarshalJSON() ([]byte, error) {
	type alias DamageEffectDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "DamageEffectDAO",
		alias:              alias(v),
	})
}
