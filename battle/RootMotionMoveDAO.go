package battle

import (
	"encoding/json"
)

type RootMotionMoveDAOBase struct {
	RootMotionMoveBaseDAOBase
	CheckCollisionType       TargetEntityType `json:"CheckCollisionType"`
	IgnoreMovableCheckInMove bool             `json:"IgnoreMovableCheckInMove"`
}

type RootMotionMoveDAO struct {
	RootMotionMoveDAOBase
}

func (*RootMotionMoveDAO) isRootMotionMoveBaseDAO() {}

func (*RootMotionMoveDAO) isSkillEntityDAO() {}

func (v RootMotionMoveDAO) MarshalJSON() ([]byte, error) {
	type alias RootMotionMoveDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "RootMotionMoveDAO",
		alias:              alias(v),
	})
}
