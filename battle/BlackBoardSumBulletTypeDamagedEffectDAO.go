package battle

import (
	"encoding/json"

	"github.com/arisu-archive/arona-flatbuffers/go/flatdata"
)

type BlackBoardSumBulletTypeDamagedEffectDAO struct {
	LogicEffectDAOBase
	Duration          int32               `json:"Duration"`
	IsDispellable     bool                `json:"IsDispellable"`
	BlackBoardKey     *string             `json:"BlackBoardKey"`
	BlackBoardKeyType BlackboardKeyType   `json:"BlackBoardKeyType"`
	BulletType        flatdata.BulletType `json:"BulletType"`
}

func (*BlackBoardSumBulletTypeDamagedEffectDAO) isLogicEffectDAO() {}

func (v BlackBoardSumBulletTypeDamagedEffectDAO) MarshalJSON() ([]byte, error) {
	type alias BlackBoardSumBulletTypeDamagedEffectDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "BlackBoardSumBulletTypeDamagedEffectDAO",
		alias:              alias(v),
	})
}
