package battle

import (
	"encoding/json"
)

type ForceMoveTargetEntityDAO struct {
	SkillEntityDAOBase
	WorldPositionToMove         Vector2           `json:"WorldPositionToMove"`
	MoveDelay                   int32             `json:"MoveDelay"`
	SpawnSameGridLayerAsInvoker bool              `json:"SpawnSameGridLayerAsInvoker"`
	Abilities                   []SkillAbilityDAO `json:"Abilities"`
}

func (*ForceMoveTargetEntityDAO) isSkillEntityDAO() {}

func (v ForceMoveTargetEntityDAO) MarshalJSON() ([]byte, error) {
	type alias ForceMoveTargetEntityDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "ForceMoveTargetEntityDAO",
		alias:              alias(v),
	})
}
