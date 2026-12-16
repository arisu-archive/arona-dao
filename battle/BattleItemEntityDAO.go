package battle

import (
	"encoding/json"
)

type BattleItemEntityDAOBase struct {
	SummonEntityDAOBase
	RecognitionRadius                      int64                  `json:"RecognitionRadius"`
	EffectRadius                           int64                  `json:"EffectRadius"`
	TargetCount                            int32                  `json:"TargetCount"`
	ActiveDelayInFrame                     int32                  `json:"ActiveDelayInFrame"`
	LogicEffectGroupIds                    []*string              `json:"LogicEffectGroupIds"`
	Abilities                              []SkillAbilityDAO      `json:"Abilities"`
	AbilitiesInOrderOfInteraction          []AbilityDAOWithOrder  `json:"AbilitiesInOrderOfInteraction"`
	InEffectRadiusAreaSpawnerEntity        *AreaSpawnerDAO        `json:"InEffectRadiusAreaSpawnerEntity"`
	InEffectRadiusSkillEntitySpawnerEntity *SkillEntitySpawnerDAO `json:"InEffectRadiusSkillEntitySpawnerEntity"`
	ApplyMovingAreaBeforeActivation        bool                   `json:"ApplyMovingAreaBeforeActivation"`
}

type BattleItemEntityDAO struct {
	BattleItemEntityDAOBase
}

func (*BattleItemEntityDAO) isSkillEntityDAO() {}

func (*BattleItemEntityDAO) isSummonEntityDAO() {}

func (v BattleItemEntityDAO) MarshalJSON() ([]byte, error) {
	type alias BattleItemEntityDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "BattleItemEntityDAO",
		alias:              alias(v),
	})
}
