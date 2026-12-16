package battle

import (
	"encoding/json"

	"github.com/arisu-archive/arona-flatbuffers/go/flatdata"
)

type CountListTacticRangeModifierDAO struct {
	CountListModifierDAOBase
	TacticRangeList []flatdata.TacticRange `json:"TacticRangeList"`
}

func (*CountListTacticRangeModifierDAO) isSkillAbilityModifierDAO() {}

func (v CountListTacticRangeModifierDAO) MarshalJSON() ([]byte, error) {
	type alias CountListTacticRangeModifierDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "CountListTacticRangeModifierDAO",
		alias:              alias(v),
	})
}
