package battle

import (
	"encoding/json"

	"github.com/arisu-archive/arona-flatbuffers/go/flatdata"
)

type EchelonExtensionTypeModifierDAO struct {
	SkillAbilityModifierDAOBase
	IncludeType          IncludeType                   `json:"IncludeType"`
	EchelonExtensionType flatdata.EchelonExtensionType `json:"EchelonExtensionType"`
}

func (*EchelonExtensionTypeModifierDAO) isSkillAbilityModifierDAO() {}

func (v EchelonExtensionTypeModifierDAO) MarshalJSON() ([]byte, error) {
	type alias EchelonExtensionTypeModifierDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "EchelonExtensionTypeModifierDAO",
		alias:              alias(v),
	})
}
