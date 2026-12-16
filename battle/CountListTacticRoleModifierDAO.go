package battle

import (
	"encoding/json"

	"github.com/arisu-archive/arona-flatbuffers/go/flatdata"
)

type CountListTacticRoleModifierDAO struct {
	CountListModifierDAOBase
	TacticRoleList       []flatdata.TacticRole       `json:"TacticRoleList"`
	TacticEntityTypeList []flatdata.TacticEntityType `json:"TacticEntityTypeList"`
}

func (*CountListTacticRoleModifierDAO) isSkillAbilityModifierDAO() {}

func (v CountListTacticRoleModifierDAO) MarshalJSON() ([]byte, error) {
	type alias CountListTacticRoleModifierDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "CountListTacticRoleModifierDAO",
		alias:              alias(v),
	})
}
