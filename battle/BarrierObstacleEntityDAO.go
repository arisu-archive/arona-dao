package battle

import (
	"encoding/json"

	"github.com/arisu-archive/arona-flatbuffers/go/flatdata"
)

type BarrierObstacleEntityDAO struct {
	SummonEntityDAOBase
	InitialAbilities              []SkillAbilityDAO           `json:"InitialAbilities"`
	InitialSkillEntitySpawnerData *SkillEntitySpawnerDAO      `json:"InitialSkillEntitySpawnerData"`
	BarrierShape                  BarrierShape                `json:"BarrierShape"`
	ShapeParameters               []float32                   `json:"ShapeParameters"`
	ArmorType                     flatdata.ArmorType          `json:"ArmorType"`
	MaterialType                  flatdata.EntityMaterialType `json:"MaterialType"`
	ApplyLogicEffectToTarget      []SkillAbilityDAO           `json:"ApplyLogicEffectToTarget"`
	FixDirection                  bool                        `json:"FixDirection"`
}

func (*BarrierObstacleEntityDAO) isSkillEntityDAO() {}

func (*BarrierObstacleEntityDAO) isSummonEntityDAO() {}

func (v BarrierObstacleEntityDAO) MarshalJSON() ([]byte, error) {
	type alias BarrierObstacleEntityDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "BarrierObstacleEntityDAO",
		alias:              alias(v),
	})
}
