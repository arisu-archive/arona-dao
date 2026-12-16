package battle

import (
	"encoding/json"

	"github.com/arisu-archive/arona-flatbuffers/go/flatdata"
)

type CanNotTargetObstacleEffectDAO struct {
	LogicEffectDAOBase
	Dispellable          bool                  `json:"Dispellable"`
	EndCondition         flatdata.EndCondition `json:"EndCondition"`
	EndConditionArgument int32                 `json:"EndConditionArgument"`
}

func (*CanNotTargetObstacleEffectDAO) isLogicEffectDAO() {}

func (v CanNotTargetObstacleEffectDAO) MarshalJSON() ([]byte, error) {
	type alias CanNotTargetObstacleEffectDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "CanNotTargetObstacleEffectDAO",
		alias:              alias(v),
	})
}
