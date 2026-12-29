package stage

import (
	"encoding/json"
)

type GroundCommandBattleAdditionalUISet struct {
	GroundCommandBase
	PrefabPath                 *string                   `json:"PrefabPath"`
	DataParameters             []*AdditioinalUIParameter `json:"dataParameters"`
	DecoParameters             []*AdditioinalUIParameter `json:"decoParameters"`
	UIPath                     *string                   `json:"UIPath"`
	AdditionalUIDataParameters []*AdditioinalUIParameter `json:"AdditionalUIDataParameters"`
	AdditionalUIDecoParameters []*AdditioinalUIParameter `json:"AdditionalUIDecoParameters"`
}

func (*GroundCommandBattleAdditionalUISet) isGroundCommand() {}

func (v GroundCommandBattleAdditionalUISet) MarshalJSON() ([]byte, error) {
	type alias GroundCommandBattleAdditionalUISet
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "GroundCommandBattleAdditionalUISet",
		alias:              alias(v),
	})
}
