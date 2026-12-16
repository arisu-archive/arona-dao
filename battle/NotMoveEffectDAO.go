package battle

import (
	"encoding/json"

	"github.com/arisu-archive/arona-flatbuffers/go/flatdata"
)

type NotMoveEffectDAO struct {
	LogicEffectDAOBase
	EndCondition         flatdata.EndCondition `json:"EndCondition"`
	EndConditionArgument int32                 `json:"EndConditionArgument"`
	Dispellable          bool                  `json:"Dispellable"`
	IncludeRootMotion    bool                  `json:"IncludeRootMotion"`
	ImmuneKnockback      bool                  `json:"ImmuneKnockback"`
}

func (*NotMoveEffectDAO) isLogicEffectDAO() {}

func (v NotMoveEffectDAO) MarshalJSON() ([]byte, error) {
	type alias NotMoveEffectDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "NotMoveEffectDAO",
		alias:              alias(v),
	})
}
