package stage

import (
	"encoding/json"
)

type GroundCommandReleaseMovePathToDestructibleProjectile struct {
	GroundCommandBase
	TargetEntityName *string `json:"TargetEntityName"`
}

func (*GroundCommandReleaseMovePathToDestructibleProjectile) isGroundCommand() {}

func (v GroundCommandReleaseMovePathToDestructibleProjectile) MarshalJSON() ([]byte, error) {
	type alias GroundCommandReleaseMovePathToDestructibleProjectile
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "GroundCommandReleaseMovePathToDestructibleProjectile",
		alias:              alias(v),
	})
}
