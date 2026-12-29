package stage

import (
	"encoding/json"
)

type GroundCommandSkipUntargetableCheckInMove struct {
	GroundCommandBase
	Skip bool `json:"Skip"`
}

func (*GroundCommandSkipUntargetableCheckInMove) isGroundCommand() {}

func (v GroundCommandSkipUntargetableCheckInMove) MarshalJSON() ([]byte, error) {
	type alias GroundCommandSkipUntargetableCheckInMove
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "GroundCommandSkipUntargetableCheckInMove",
		alias:              alias(v),
	})
}
