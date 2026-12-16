package battle

import (
	"encoding/json"
)

type NormalAttackBulletEntityDAO struct {
	TargetSkillEntityDAOBase
	Speed int64 `json:"Speed"`
}

func (*NormalAttackBulletEntityDAO) isSkillEntityDAO() {}

func (v NormalAttackBulletEntityDAO) MarshalJSON() ([]byte, error) {
	type alias NormalAttackBulletEntityDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "NormalAttackBulletEntityDAO",
		alias:              alias(v),
	})
}
