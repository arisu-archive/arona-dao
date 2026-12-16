package battle

import (
	"encoding/json"

	"github.com/arisu-archive/arona-flatbuffers/go/flatdata"
)

type CountTagConditionalModifierDAO struct {
	SkillAbilityModifierDAOBase
	IncludeType       IncludeType      `json:"IncludeType"`
	TagConstraintsInt []flatdata.Tag   `json:"TagConstraintsInt"`
	Count             int32            `json:"Count"`
	DiffOperator      DiffOperatorType `json:"DiffOperator"`
}

func (*CountTagConditionalModifierDAO) isSkillAbilityModifierDAO() {}

func (v CountTagConditionalModifierDAO) MarshalJSON() ([]byte, error) {
	type alias CountTagConditionalModifierDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "CountTagConditionalModifierDAO",
		alias:              alias(v),
	})
}
