package stage

import (
	"encoding/json"
)

type GroundCommandBattleAdditionalUIAction struct {
	GroundCommandBase
	PrefabPath                   *string                   `json:"PrefabPath"`
	DecoParameters               []*AdditioinalUIParameter `json:"decoParameters"`
	ActionParameters             []*AdditioinalUIParameter `json:"actionParameters"`
	UIPath                       *string                   `json:"UIPath"`
	AdditionalUIActionParameters []*AdditioinalUIParameter `json:"AdditionalUIActionParameters"`
	AdditionalUIDecoParameters   []*AdditioinalUIParameter `json:"AdditionalUIDecoParameters"`
}

func (*GroundCommandBattleAdditionalUIAction) isGroundCommand() {}

func (v GroundCommandBattleAdditionalUIAction) MarshalJSON() ([]byte, error) {
	type alias GroundCommandBattleAdditionalUIAction
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "GroundCommandBattleAdditionalUIAction",
		alias:              alias(v),
	})
}
