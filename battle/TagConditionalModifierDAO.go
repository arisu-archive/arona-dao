package battle

import (
	"encoding/json"

	"github.com/arisu-archive/arona-flatbuffers/go/flatdata"
)

type TagConditionalModifierDAO struct {
	SkillAbilityModifierDAOBase
	IncludeType       IncludeType    `json:"IncludeType"`
	TagConstraintsInt []flatdata.Tag `json:"TagConstraintsInt"`
}

func (*TagConditionalModifierDAO) isSkillAbilityModifierDAO() {}

func (v TagConditionalModifierDAO) MarshalJSON() ([]byte, error) {
	type alias TagConditionalModifierDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "TagConditionalModifierDAO",
		alias:              alias(v),
	})
}
