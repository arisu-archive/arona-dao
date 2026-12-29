package stage

import (
	"encoding/json"
)

type GroundCommandFindGift struct {
	GroundCommandBase
	UniqueName              *string   `json:"UniqueName"`
	SpawnPointCommandIdList []*string `json:"SpawnPointCommandIdList"`
	SpawnDelay              float32   `json:"SpawnDelay"`
}

func (*GroundCommandFindGift) isGroundCommand() {}

func (v GroundCommandFindGift) MarshalJSON() ([]byte, error) {
	type alias GroundCommandFindGift
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "GroundCommandFindGift",
		alias:              alias(v),
	})
}
