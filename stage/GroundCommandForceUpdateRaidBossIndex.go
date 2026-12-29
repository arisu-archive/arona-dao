package stage

import (
	"encoding/json"
)

type GroundCommandForceUpdateRaidBossIndex struct {
	GroundCommandBase
	RaidBossIndex int32 `json:"RaidBossIndex"`
}

func (*GroundCommandForceUpdateRaidBossIndex) isGroundCommand() {}

func (v GroundCommandForceUpdateRaidBossIndex) MarshalJSON() ([]byte, error) {
	type alias GroundCommandForceUpdateRaidBossIndex
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "GroundCommandForceUpdateRaidBossIndex",
		alias:              alias(v),
	})
}
