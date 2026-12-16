package battle

import (
	"encoding/json"

	"github.com/arisu-archive/arona-flatbuffers/go/flatdata"
)

type DamageByHitEffectDAO struct {
	LogicEffectDAOBase
	Amount                            int64                      `json:"Amount"`
	BonusSourceFirst                  flatdata.StatType          `json:"BonusSourceFirst"`
	BonusRateFirst                    int64                      `json:"BonusRateFirst"`
	Duration                          int32                      `json:"Duration"`
	TriggerType                       DamageByHitTriggerType     `json:"TriggerType"`
	IsDispellable                     bool                       `json:"IsDispellable"`
	ApplyBulletType                   bool                       `json:"ApplyBulletType"`
	ApplyDefense                      bool                       `json:"ApplyDefense"`
	ApplyDamageRatio                  DamageRatioApplyType       `json:"ApplyDamageRatio"`
	ApplyDamageRatio2                 DamageRatioApplyType       `json:"ApplyDamageRatio2"`
	RemoveCondition                   DamageByHitRemoveCondition `json:"RemoveCondition"`
	RemoveConditionArgument           int32                      `json:"RemoveConditionArgument"`
	AddSource                         ExtraStatType              `json:"AddSource"`
	AddRate                           int64                      `json:"AddRate"`
	MaxDamageRate                     int64                      `json:"MaxDamageRate"`
	BonusSourceBlackboardKeyString    *string                    `json:"BonusSourceBlackboardKeyString"`
	BonusSourceBlackboardKeyType      BlackboardKeyType          `json:"BonusSourceBlackboardKeyType"`
	BonusRateBlackboard               int64                      `json:"BonusRateBlackboard"`
	IgnoreMaxDamageForBlackboardBonus bool                       `json:"IgnoreMaxDamageForBlackboardBonus"`
	DefensePenetrationRate            int64                      `json:"DefensePenetrationRate"`
	TriggerArgument                   *string                    `json:"TriggerArgument"`
	AddTriggerValueRate               int64                      `json:"AddTriggerValueRate"`
	IgnoreShield                      bool                       `json:"IgnoreShield"`
	DoNotKillTarget                   bool                       `json:"DoNotKillTarget"`
	ApplyStability                    bool                       `json:"ApplyStability"`
	ApplyTerrainAdaptationDamage      bool                       `json:"ApplyTerrainAdaptationDamage"`
	ApplyExDamagedRatio               bool                       `json:"ApplyExDamagedRatio"`
	ForceFloaterHide                  bool                       `json:"ForceFloaterHide"`
	ApplyEnhanceExDamageRate          bool                       `json:"ApplyEnhanceExDamageRate"`
	ApplyEnhanceBasicsDamageRate      bool                       `json:"ApplyEnhanceBasicsDamageRate"`
	OverrideSkillType                 SkillType                  `json:"OverrideSkillType"`
	OverrideSkillDamageType           SkillType                  `json:"OverrideSkillDamageType"`
	ApplyEnhanceBulletType            bool                       `json:"ApplyEnhanceBulletType"`
	OverrideBulletType                bool                       `json:"OverrideBulletType"`
	BulletTypeToOverride              flatdata.BulletType        `json:"BulletTypeToOverride"`
	ApplyEnhanceWeakDamageRate        bool                       `json:"ApplyEnhanceWeakDamageRate"`
	ApplyWeakDamagedRatio             bool                       `json:"ApplyWeakDamagedRatio"`
	ApplyEffectiveDamagedRatio        bool                       `json:"ApplyEffectiveDamagedRatio"`
	ApplyNormalDamagedRatio           bool                       `json:"ApplyNormalDamagedRatio"`
	ApplyResistDamagedRatio           bool                       `json:"ApplyResistDamagedRatio"`
	ApplyLevelFactor                  bool                       `json:"ApplyLevelFactor"`
	ApplyDamageRatioSynergyBulletType bool                       `json:"ApplyDamageRatioSynergyBulletType"`
	ApplyObstacleDamageRatio          bool                       `json:"ApplyObstacleDamageRatio"`
}

func (*DamageByHitEffectDAO) isLogicEffectDAO() {}

func (v DamageByHitEffectDAO) MarshalJSON() ([]byte, error) {
	type alias DamageByHitEffectDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "DamageByHitEffectDAO",
		alias:              alias(v),
	})
}
