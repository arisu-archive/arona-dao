package stage

import (
	"encoding/json"
)

type GroundCommandSetMovePathToDestructibleProjectile struct {
	GroundCommandBase
	TargetEntityName       *string   `json:"TargetEntityName"`
	MovePointCommandIdList []*string `json:"MovePointCommandIdList"`
	SetRepeatMove          bool      `json:"SetRepeatMove"`
}

func (*GroundCommandSetMovePathToDestructibleProjectile) isGroundCommand() {}

func (v GroundCommandSetMovePathToDestructibleProjectile) MarshalJSON() ([]byte, error) {
	type alias GroundCommandSetMovePathToDestructibleProjectile
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "GroundCommandSetMovePathToDestructibleProjectile",
		alias:              alias(v),
	})
}
