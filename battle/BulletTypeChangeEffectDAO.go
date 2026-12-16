package battle

import (
	"encoding/json"

	"github.com/arisu-archive/arona-flatbuffers/go/flatdata"
)

type BulletTypeChangeEffectDAO struct {
	LogicEffectDAOBase
	EndCondition         LogicEffectEndCondition `json:"EndCondition"`
	EndConditionArgument int32                   `json:"EndConditionArgument"`
	ChangeBulletType     flatdata.BulletType     `json:"ChangeBulletType"`
	IsChangeNormal       bool                    `json:"IsChangeNormal"`
	IsChangeEx           bool                    `json:"IsChangeEx"`
	IsChangePublic       bool                    `json:"IsChangePublic"`
	IsChangeLeader       bool                    `json:"IsChangeLeader"`
	IsChangePassive      bool                    `json:"IsChangePassive"`
	IsChangeExtraPassive bool                    `json:"IsChangeExtraPassive"`
	Dispellable          bool                    `json:"Dispellable"`
}

func (*BulletTypeChangeEffectDAO) isLogicEffectDAO() {}

func (v BulletTypeChangeEffectDAO) MarshalJSON() ([]byte, error) {
	type alias BulletTypeChangeEffectDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "BulletTypeChangeEffectDAO",
		alias:              alias(v),
	})
}
