package battle

import (
	"encoding/json"

	"github.com/arisu-archive/arona-flatbuffers/go/flatdata"
)

type DummyEffectDAO struct {
	LogicEffectDAOBase
	EndCondition              flatdata.EndCondition `json:"EndCondition"`
	EndConditionArgument      int32                 `json:"EndConditionArgument"`
	StackSameEffectApplied    bool                  `json:"StackSameEffectApplied"`
	StackSameEffectCount      int32                 `json:"StackSameEffectCount"`
	ExpireOldIfStackCountOver bool                  `json:"ExpireOldIfStackCountOver"`
	IsDispellable             bool                  `json:"IsDispellable"`
}

func (*DummyEffectDAO) isLogicEffectDAO() {}

func (v DummyEffectDAO) MarshalJSON() ([]byte, error) {
	type alias DummyEffectDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "DummyEffectDAO",
		alias:              alias(v),
	})
}
