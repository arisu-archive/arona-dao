package battle

import (
	"encoding/json"
)

type CountEntityListCombinedModifierDAO struct {
	CountListModifierDAOBase
	CheckEntityInCircle      bool                               `json:"CheckEntityInCircle"`
	EntityInCircle           *EntityInCircleCondition           `json:"EntityInCircle"`
	CheckLogicEffectCategory bool                               `json:"CheckLogicEffectCategory"`
	LogicEffectCategory      *LogicEffectCategoryCondition      `json:"LogicEffectCategory"`
	CheckLogicEffectGroupId  bool                               `json:"CheckLogicEffectGroupId"`
	LogicEffectGroupId       *LogicEffectGroupIdCondition       `json:"LogicEffectGroupId"`
	CheckTemplateId          bool                               `json:"CheckTemplateId"`
	TemplateId               *TemplateIdCondition               `json:"TemplateId"`
	CheckLogicEffectType     bool                               `json:"CheckLogicEffectType"`
	LogicEffectType          *LogicEffectTypeCondition          `json:"LogicEffectType"`
	CheckTacticRole          bool                               `json:"CheckTacticRole"`
	TacticRole               *TacticRoleCondition               `json:"TacticRole"`
	CheckTacticEntityType    bool                               `json:"CheckTacticEntityType"`
	TacticEntityType         *ModifierTacticEntityTypeCondition `json:"TacticEntityType"`
	CheckSquadType           bool                               `json:"CheckSquadType"`
	SquadType                *SquadTypeCondition                `json:"SquadType"`
	CheckBulletType          bool                               `json:"CheckBulletType"`
	BulletType               *BulletTypeCondition               `json:"BulletType"`
	CheckArmorType           bool                               `json:"CheckArmorType"`
	ArmorType                *ArmorTypeCondition                `json:"ArmorType"`
	Operator                 CheckConditionOperator             `json:"Operator"`
}

func (*CountEntityListCombinedModifierDAO) isSkillAbilityModifierDAO() {}

func (v CountEntityListCombinedModifierDAO) MarshalJSON() ([]byte, error) {
	type alias CountEntityListCombinedModifierDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "CountEntityListCombinedModifierDAO",
		alias:              alias(v),
	})
}
