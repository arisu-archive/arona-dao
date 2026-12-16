package battle

import (
	"encoding/json"

	"github.com/arisu-archive/arona-flatbuffers/go/flatdata"
)

type ChangeDamageOverTimeEffectDAO struct {
	LogicEffectDAOBase
	Amount                            int64                         `json:"Amount"`
	BonusSourceFirst                  flatdata.StatType             `json:"BonusSourceFirst"`
	BonusRateFirst                    int64                         `json:"BonusRateFirst"`
	Duration                          int32                         `json:"Duration"`
	Period                            int32                         `json:"Period"`
	IsDispellable                     bool                          `json:"IsDispellable"`
	ApplyBulletType                   bool                          `json:"ApplyBulletType"`
	ApplyDefense                      bool                          `json:"ApplyDefense"`
	ApplyDamageRatio                  DamageRatioApplyType          `json:"ApplyDamageRatio"`
	ApplyDamageRatio2                 DamageRatioApplyType          `json:"ApplyDamageRatio2"`
	RemoveCondition                   DamageOverTimeRemoveCondition `json:"RemoveCondition"`
	RemoveConditionArgument           int32                         `json:"RemoveConditionArgument"`
	AddSource                         ExtraStatType                 `json:"AddSource"`
	AddRate                           int64                         `json:"AddRate"`
	MaxDamageRate                     int64                         `json:"MaxDamageRate"`
	BonusSourceBlackboardKeyString    *string                       `json:"BonusSourceBlackboardKeyString"`
	BonusSourceBlackboardKeyType      BlackboardKeyType             `json:"BonusSourceBlackboardKeyType"`
	BonusRateBlackboard               int64                         `json:"BonusRateBlackboard"`
	IgnoreMaxDamageForBlackboardBonus bool                          `json:"IgnoreMaxDamageForBlackboardBonus"`
	DefensePenetrationRate            int64                         `json:"DefensePenetrationRate"`
	ChangeDamageRate                  int64                         `json:"ChangeDamageRate"`
	MaxChangeDamageRate               int64                         `json:"MaxChangeDamageRate"`
	MinChangeDamageRate               int64                         `json:"MinChangeDamageRate"`
	IgnoreShield                      bool                          `json:"IgnoreShield"`
	DoNotKillTarget                   bool                          `json:"DoNotKillTarget"`
	ApplyStability                    bool                          `json:"ApplyStability"`
	ApplyTerrainAdaptationDamage      bool                          `json:"ApplyTerrainAdaptationDamage"`
	ApplyExDamagedRatio               bool                          `json:"ApplyExDamagedRatio"`
	ForceFloaterHide                  bool                          `json:"ForceFloaterHide"`
	ApplyEnhanceExDamageRate          bool                          `json:"ApplyEnhanceExDamageRate"`
	ApplyEnhanceBasicsDamageRate      bool                          `json:"ApplyEnhanceBasicsDamageRate"`
	OverrideSkillType                 SkillType                     `json:"OverrideSkillType"`
	OverrideSkillDamageType           SkillType                     `json:"OverrideSkillDamageType"`
	ApplyEnhanceBulletType            bool                          `json:"ApplyEnhanceBulletType"`
	OverrideBulletType                bool                          `json:"OverrideBulletType"`
	BulletTypeToOverride              flatdata.BulletType           `json:"BulletTypeToOverride"`
	ApplyEnhanceWeakDamageRate        bool                          `json:"ApplyEnhanceWeakDamageRate"`
	ApplyWeakDamagedRatio             bool                          `json:"ApplyWeakDamagedRatio"`
	ApplyEffectiveDamagedRatio        bool                          `json:"ApplyEffectiveDamagedRatio"`
	ApplyNormalDamagedRatio           bool                          `json:"ApplyNormalDamagedRatio"`
	ApplyResistDamagedRatio           bool                          `json:"ApplyResistDamagedRatio"`
	ApplyLevelFactor                  bool                          `json:"ApplyLevelFactor"`
	ApplyDamageRatioSynergyBulletType bool                          `json:"ApplyDamageRatioSynergyBulletType"`
	ApplyObstacleDamageRatio          bool                          `json:"ApplyObstacleDamageRatio"`
}

func (*ChangeDamageOverTimeEffectDAO) isLogicEffectDAO() {}

func (v ChangeDamageOverTimeEffectDAO) MarshalJSON() ([]byte, error) {
	type alias ChangeDamageOverTimeEffectDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "ChangeDamageOverTimeEffectDAO",
		alias:              alias(v),
	})
}
