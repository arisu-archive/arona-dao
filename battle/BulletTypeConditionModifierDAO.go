package battle

import (
	"encoding/json"

	"github.com/arisu-archive/arona-flatbuffers/go/flatdata"
)

type BulletTypeConditionModifierDAO struct {
	SkillAbilityModifierDAOBase
	BulletType  flatdata.BulletType `json:"BulletType"`
	IncludeType IncludeType         `json:"IncludeType"`
}

func (*BulletTypeConditionModifierDAO) isSkillAbilityModifierDAO() {}

func (v BulletTypeConditionModifierDAO) MarshalJSON() ([]byte, error) {
	type alias BulletTypeConditionModifierDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "BulletTypeConditionModifierDAO",
		alias:              alias(v),
	})
}
