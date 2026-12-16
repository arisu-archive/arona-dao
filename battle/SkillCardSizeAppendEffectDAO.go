package battle

import (
	"encoding/json"

	"github.com/arisu-archive/arona-flatbuffers/go/flatdata"
)

type SkillCardSizeAppendEffectDAO struct {
	LogicEffectDAOBase
	EndCondition            flatdata.EndCondition `json:"EndCondition"`
	EndConditionArgument    int32                 `json:"EndConditionArgument"`
	IsDispellable           bool                  `json:"IsDispellable"`
	ThemeUIPath             *string               `json:"ThemeUIPath"`
	AppendSize              int32                 `json:"AppendSize"`
	AppendThumbnailPathList *string               `json:"AppendThumbnailPathList"`
	DataKeyList             *string               `json:"DataKeyList"`
	DataValList             *string               `json:"DataValList"`
}

func (*SkillCardSizeAppendEffectDAO) isLogicEffectDAO() {}

func (v SkillCardSizeAppendEffectDAO) MarshalJSON() ([]byte, error) {
	type alias SkillCardSizeAppendEffectDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "SkillCardSizeAppendEffectDAO",
		alias:              alias(v),
	})
}
