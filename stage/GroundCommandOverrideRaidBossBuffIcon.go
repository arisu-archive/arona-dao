package stage

import (
	"encoding/json"
)

type GroundCommandOverrideRaidBossBuffIcon struct {
	GroundCommandBase
}

func (*GroundCommandOverrideRaidBossBuffIcon) isGroundCommand() {}

func (v GroundCommandOverrideRaidBossBuffIcon) MarshalJSON() ([]byte, error) {
	type alias GroundCommandOverrideRaidBossBuffIcon
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "GroundCommandOverrideRaidBossBuffIcon",
		alias:              alias(v),
	})
}
