package battle

import (
	"encoding/json"
)

type RootMotionMoveWithSpeedDAO struct {
	RootMotionMoveDAOBase
	MoveSpeed int64 `json:"MoveSpeed"`
}

func (*RootMotionMoveWithSpeedDAO) isRootMotionMoveBaseDAO() {}

func (*RootMotionMoveWithSpeedDAO) isSkillEntityDAO() {}

func (v RootMotionMoveWithSpeedDAO) MarshalJSON() ([]byte, error) {
	type alias RootMotionMoveWithSpeedDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "RootMotionMoveWithSpeedDAO",
		alias:              alias(v),
	})
}
