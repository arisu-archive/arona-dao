package stage

import (
	"encoding/json"
)

type GroundCommandSpawnPlayer struct {
	GroundCommandBase
	IsEnemy                bool `json:"IsEnemy"`
	IgnoreSkillCardShuffle bool `json:"IgnoreSkillCardShuffle"`
}

func (*GroundCommandSpawnPlayer) isGroundCommand() {}

func (v GroundCommandSpawnPlayer) MarshalJSON() ([]byte, error) {
	type alias GroundCommandSpawnPlayer
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "GroundCommandSpawnPlayer",
		alias:              alias(v),
	})
}
