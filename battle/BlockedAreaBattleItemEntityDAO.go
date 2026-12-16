package battle

import (
	"encoding/json"
)

type BlockedAreaBattleItemEntityDAO struct {
	BattleItemEntityDAOBase
}

func (*BlockedAreaBattleItemEntityDAO) isSkillEntityDAO() {}

func (*BlockedAreaBattleItemEntityDAO) isSummonEntityDAO() {}

func (v BlockedAreaBattleItemEntityDAO) MarshalJSON() ([]byte, error) {
	type alias BlockedAreaBattleItemEntityDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "BlockedAreaBattleItemEntityDAO",
		alias:              alias(v),
	})
}
