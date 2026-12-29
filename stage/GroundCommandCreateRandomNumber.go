package stage

import (
	"encoding/json"
)

type GroundCommandCreateRandomNumber struct {
	GroundCommandBase
	EntityConditionId *string `json:"EntityConditionId"`
	Range             int32   `json:"Range"`
}

func (*GroundCommandCreateRandomNumber) isGroundCommand() {}

func (v GroundCommandCreateRandomNumber) MarshalJSON() ([]byte, error) {
	type alias GroundCommandCreateRandomNumber
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "GroundCommandCreateRandomNumber",
		alias:              alias(v),
	})
}
