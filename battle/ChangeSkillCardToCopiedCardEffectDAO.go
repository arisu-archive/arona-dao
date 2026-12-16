package battle

import (
	"encoding/json"
)

type ChangeSkillCardToCopiedCardEffectDAO struct {
	LogicEffectDAOBase
	Dispellable                  bool                        `json:"Dispellable"`
	CopiedCardCostRefer          ChangeSkillCardCostBaseType `json:"CopiedCardCostRefer"`
	CopiedCardCostModifyByRatio  int64                       `json:"CopiedCardCostModifyByRatio"`
	CopiedCardCostModifyByAmount int32                       `json:"CopiedCardCostModifyByAmount"`
}

func (*ChangeSkillCardToCopiedCardEffectDAO) isLogicEffectDAO() {}

func (v ChangeSkillCardToCopiedCardEffectDAO) MarshalJSON() ([]byte, error) {
	type alias ChangeSkillCardToCopiedCardEffectDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "ChangeSkillCardToCopiedCardEffectDAO",
		alias:              alias(v),
	})
}
