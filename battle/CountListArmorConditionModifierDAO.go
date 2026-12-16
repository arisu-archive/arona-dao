package battle

import (
	"encoding/json"

	"github.com/arisu-archive/arona-flatbuffers/go/flatdata"
)

type CountListArmorConditionModifierDAO struct {
	CountListModifierDAOBase
	ArmorTypeList []flatdata.ArmorType `json:"ArmorTypeList"`
}

func (*CountListArmorConditionModifierDAO) isSkillAbilityModifierDAO() {}

func (v CountListArmorConditionModifierDAO) MarshalJSON() ([]byte, error) {
	type alias CountListArmorConditionModifierDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "CountListArmorConditionModifierDAO",
		alias:              alias(v),
	})
}
