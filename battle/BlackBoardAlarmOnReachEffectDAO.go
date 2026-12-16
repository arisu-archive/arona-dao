package battle

import (
	"encoding/json"
)

type BlackBoardAlarmOnReachEffectDAO struct {
	LogicEffectDAOBase
	Duration               int32             `json:"Duration"`
	IsDispellable          bool              `json:"IsDispellable"`
	BlackBoardKey          *string           `json:"BlackBoardKey"`
	BlackBoardKeyType      BlackboardKeyType `json:"BlackBoardKeyType"`
	AlarmValue             int64             `json:"AlarmValue"`
	AlarmEffectGroupIdList *string           `json:"AlarmEffectGroupIdList"`
	NoAlarmSkillSlotList   *string           `json:"NoAlarmSkillSlotList"`
}

func (*BlackBoardAlarmOnReachEffectDAO) isLogicEffectDAO() {}

func (v BlackBoardAlarmOnReachEffectDAO) MarshalJSON() ([]byte, error) {
	type alias BlackBoardAlarmOnReachEffectDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "BlackBoardAlarmOnReachEffectDAO",
		alias:              alias(v),
	})
}
