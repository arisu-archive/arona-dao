package stage

import (
	"encoding/json"
)

type GroundCommandShowFeverUI struct {
	GroundCommandBase
	TargetSideId                      TargetSideId `json:"TargetSideId"`
	ConditionIdToCheckTargetSideEnemy *string      `json:"ConditionIdToCheckTargetSideEnemy"`
	CheckAlreadyAppliedLogicEffect    bool         `json:"CheckAlreadyAppliedLogicEffect"`
	LogicEffectCheckList              []*string    `json:"LogicEffectCheckList"`
	ShowMaxCount                      int32        `json:"ShowMaxCount"`
	Show                              bool         `json:"Show"`
}

func (*GroundCommandShowFeverUI) isGroundCommand() {}

func (v GroundCommandShowFeverUI) MarshalJSON() ([]byte, error) {
	type alias GroundCommandShowFeverUI
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "GroundCommandShowFeverUI",
		alias:              alias(v),
	})
}
