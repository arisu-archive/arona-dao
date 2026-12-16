package battle

import (
	"encoding/json"
)

type TransferredDamageEffectDAO struct {
	LogicEffectDAOBase
	IgnoreShield            bool      `json:"IgnoreShield"`
	DoNotKillTarget         bool      `json:"DoNotKillTarget"`
	TransferHitResultType   bool      `json:"TransferHitResultType"`
	ForceFloaterHide        bool      `json:"ForceFloaterHide"`
	OverrideSkillType       SkillType `json:"OverrideSkillType"`
	OverrideSkillDamageType SkillType `json:"OverrideSkillDamageType"`
}

func (*TransferredDamageEffectDAO) isLogicEffectDAO() {}

func (v TransferredDamageEffectDAO) MarshalJSON() ([]byte, error) {
	type alias TransferredDamageEffectDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "TransferredDamageEffectDAO",
		alias:              alias(v),
	})
}
