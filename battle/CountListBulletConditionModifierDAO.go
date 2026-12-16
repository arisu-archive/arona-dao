package battle

import (
	"encoding/json"

	"github.com/arisu-archive/arona-flatbuffers/go/flatdata"
)

type CountListBulletConditionModifierDAO struct {
	CountListModifierDAOBase
	BulletTypeList []flatdata.BulletType `json:"BulletTypeList"`
}

func (*CountListBulletConditionModifierDAO) isSkillAbilityModifierDAO() {}

func (v CountListBulletConditionModifierDAO) MarshalJSON() ([]byte, error) {
	type alias CountListBulletConditionModifierDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "CountListBulletConditionModifierDAO",
		alias:              alias(v),
	})
}
