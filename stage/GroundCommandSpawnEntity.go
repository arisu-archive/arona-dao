package stage

import (
	"encoding/json"
)

type GroundCommandSpawnEntity struct {
	GroundCommandBase
	Interval int64 `json:"Interval"`
}

func (*GroundCommandSpawnEntity) isGroundCommand() {}

func (v GroundCommandSpawnEntity) MarshalJSON() ([]byte, error) {
	type alias GroundCommandSpawnEntity
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "GroundCommandSpawnEntity",
		alias:              alias(v),
	})
}
