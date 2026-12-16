package battle

import (
	"encoding/json"

	"github.com/arisu-archive/arona-flatbuffers/go/flatdata"
)

type ArmorConditionModifierDAO struct {
	SkillAbilityModifierDAOBase
	ArmorType   flatdata.ArmorType `json:"ArmorType"`
	IncludeType IncludeType        `json:"IncludeType"`
}

func (*ArmorConditionModifierDAO) isSkillAbilityModifierDAO() {}

func (v ArmorConditionModifierDAO) MarshalJSON() ([]byte, error) {
	type alias ArmorConditionModifierDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "ArmorConditionModifierDAO",
		alias:              alias(v),
	})
}
