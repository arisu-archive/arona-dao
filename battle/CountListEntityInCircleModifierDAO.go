package battle

import (
	"encoding/json"
)

type CountListEntityInCircleModifierDAO struct {
	CountListModifierDAOBase
	BaseEntity      BaseEntityType   `json:"BaseEntity"`
	RangeMin        int32            `json:"RangeMin"`
	RangeMax        int32            `json:"RangeMax"`
	ApplyEntityType TargetEntityType `json:"ApplyEntityType"`
}

func (*CountListEntityInCircleModifierDAO) isSkillAbilityModifierDAO() {}

func (v CountListEntityInCircleModifierDAO) MarshalJSON() ([]byte, error) {
	type alias CountListEntityInCircleModifierDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "CountListEntityInCircleModifierDAO",
		alias:              alias(v),
	})
}
