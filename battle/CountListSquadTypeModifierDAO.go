package battle

import (
	"encoding/json"

	"github.com/arisu-archive/arona-flatbuffers/go/flatdata"
)

type CountListSquadTypeModifierDAO struct {
	CountListModifierDAOBase
	SquadTypeList        []flatdata.SquadType        `json:"SquadTypeList"`
	TacticEntityTypeList []flatdata.TacticEntityType `json:"TacticEntityTypeList"`
}

func (*CountListSquadTypeModifierDAO) isSkillAbilityModifierDAO() {}

func (v CountListSquadTypeModifierDAO) MarshalJSON() ([]byte, error) {
	type alias CountListSquadTypeModifierDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "CountListSquadTypeModifierDAO",
		alias:              alias(v),
	})
}
