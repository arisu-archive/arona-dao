package battle

import (
	"encoding/json"

	"github.com/arisu-archive/arona-flatbuffers/go/flatdata"
)

type DamagedLimitEffectDAO struct {
	LogicEffectDAOBase
	LimitAmount                int64                 `json:"LimitAmount"`
	LimitHPRate                int64                 `json:"LimitHPRate"`
	ExtraStatType              ExtraStatType         `json:"ExtraStatType"`
	EndCondition               flatdata.EndCondition `json:"EndCondition"`
	EndConditionArgumentFirst  *string               `json:"EndConditionArgumentFirst"`
	EndConditionArgumentSecond *string               `json:"EndConditionArgumentSecond"`
	Dispellable                bool                  `json:"Dispellable"`
}

func (*DamagedLimitEffectDAO) isLogicEffectDAO() {}

func (v DamagedLimitEffectDAO) MarshalJSON() ([]byte, error) {
	type alias DamagedLimitEffectDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "DamagedLimitEffectDAO",
		alias:              alias(v),
	})
}
