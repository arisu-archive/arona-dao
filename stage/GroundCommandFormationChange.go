package stage

import (
	"encoding/json"
)

type GroundCommandFormationChange struct {
	GroundCommandBase
	TargetBeaconSectionIndex int32 `json:"TargetBeaconSectionIndex"`
	TargetBeaconIndex        int32 `json:"TargetBeaconIndex"`
	FormationGroupIdToChange int32 `json:"FormationGroupIdToChange"`
}

func (*GroundCommandFormationChange) isGroundCommand() {}

func (v GroundCommandFormationChange) MarshalJSON() ([]byte, error) {
	type alias GroundCommandFormationChange
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "GroundCommandFormationChange",
		alias:              alias(v),
	})
}
