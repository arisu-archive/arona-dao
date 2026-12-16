package battle

import (
	"encoding/json"
)

type BlackBoardMultiAlarmEffectDAO struct {
	LogicEffectDAOBase
	Duration                       int32   `json:"Duration"`
	IsDispellable                  bool    `json:"IsDispellable"`
	BlackBoardKeyList              *string `json:"BlackBoardKeyList"`
	BlackBoardKeyTypeList          *string `json:"BlackBoardKeyTypeList"`
	AlarmValueList                 *string `json:"AlarmValueList"`
	EachAlarmEffectGroupIdList     *string `json:"EachAlarmEffectGroupIdList"`
	CombinedAlarmCount             int32   `json:"CombinedAlarmCount"`
	CombinedAlarmEffectGroupIdList *string `json:"CombinedAlarmEffectGroupIdList"`
	NoAlarmSkillSlotList           *string `json:"NoAlarmSkillSlotList"`
}

func (*BlackBoardMultiAlarmEffectDAO) isLogicEffectDAO() {}

func (v BlackBoardMultiAlarmEffectDAO) MarshalJSON() ([]byte, error) {
	type alias BlackBoardMultiAlarmEffectDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "BlackBoardMultiAlarmEffectDAO",
		alias:              alias(v),
	})
}
