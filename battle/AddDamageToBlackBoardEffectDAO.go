package battle

import (
	"encoding/json"

	"github.com/arisu-archive/arona-flatbuffers/go/flatdata"
)

type AddDamageToBlackBoardEffectDAO struct {
	LogicEffectDAOBase
	EndCondition          flatdata.EndCondition      `json:"EndCondition"`
	EndConditionArgument  int32                      `json:"EndConditionArgument"`
	IsDispellable         bool                       `json:"IsDispellable"`
	BlackBoardKey         *string                    `json:"BlackBoardKey"`
	BlackBoardKeyType     BlackboardKeyType          `json:"BlackBoardKeyType"`
	BlackBoardAddValue    int64                      `json:"BlackBoardAddValue"`
	DamageInterval        int64                      `json:"DamageInterval"`
	DamageActionType      AccumulateDamageActionType `json:"DamageActionType"`
	TargetSideFilter      TargetSideId               `json:"TargetSideFilter"`
	BulletTypeFilter      flatdata.BulletType        `json:"BulletTypeFilter"`
	IncludeTransferDamage bool                       `json:"IncludeTransferDamage"`
	SkillTypeFilter       SkillType                  `json:"SkillTypeFilter"`
}

func (*AddDamageToBlackBoardEffectDAO) isLogicEffectDAO() {}

func (v AddDamageToBlackBoardEffectDAO) MarshalJSON() ([]byte, error) {
	type alias AddDamageToBlackBoardEffectDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "AddDamageToBlackBoardEffectDAO",
		alias:              alias(v),
	})
}
