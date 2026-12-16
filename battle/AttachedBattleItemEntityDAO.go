package battle

import (
	"encoding/json"
)

type AttachedBattleItemEntityDAO struct {
	BattleItemEntityDAOBase
}

func (*AttachedBattleItemEntityDAO) isSkillEntityDAO() {}

func (*AttachedBattleItemEntityDAO) isSummonEntityDAO() {}

func (v AttachedBattleItemEntityDAO) MarshalJSON() ([]byte, error) {
	type alias AttachedBattleItemEntityDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "AttachedBattleItemEntityDAO",
		alias:              alias(v),
	})
}
