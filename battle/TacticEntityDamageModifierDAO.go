package battle

import (
	"encoding/json"

	"github.com/arisu-archive/arona-flatbuffers/go/flatdata"
)

type TacticEntityDamageModifierDAO struct {
	SkillAbilityModifierDAOBase
	Multiplier   int64                     `json:"Multiplier"`
	TacticEntity flatdata.TacticEntityType `json:"TacticEntity"`
}

func (*TacticEntityDamageModifierDAO) isSkillAbilityModifierDAO() {}

func (v TacticEntityDamageModifierDAO) MarshalJSON() ([]byte, error) {
	type alias TacticEntityDamageModifierDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "TacticEntityDamageModifierDAO",
		alias:              alias(v),
	})
}
