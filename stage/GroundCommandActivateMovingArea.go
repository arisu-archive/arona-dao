package stage

import (
	"encoding/json"
)

type GroundCommandActivateMovingArea struct {
	GroundCommandBase
	PropRootMotionName                    *string              `json:"propRootMotionName"`
	AnimationName                         *string              `json:"animationName"`
	RepeatCount                           int32                `json:"repeatCount"`
	Center                                Vector2              `json:"Center"`
	Direction                             Vector2              `json:"Direction"`
	Height                                float32              `json:"Height"`
	WalkableMovingAreaSpecList            []ShapeSpecification `json:"WalkableMovingAreaSpecList"`
	ConnectedSpawnPointBaseCommandIdList  []*string            `json:"ConnectedSpawnPointBaseCommandIdList"`
	ApplyCumulativeHeight                 bool                 `json:"ApplyCumulativeHeight"`
	RestoreHeightWhenOutOfArea            bool                 `json:"RestoreHeightWhenOutOfArea"`
	MoveAirUnit                           bool                 `json:"MoveAirUnit"`
	MoveCameraRail                        bool                 `json:"MoveCameraRail"`
	KeepCameraRailPointDirectionUnchanged bool                 `json:"KeepCameraRailPointDirectionUnchanged"`
	AddedNodePerFrameXList                [][]int32            `json:"AddedNodePerFrameXList"`
	AddedNodePerFrameYList                [][]int32            `json:"AddedNodePerFrameYList"`
	RemovedNodePerFrameXList              [][]int32            `json:"RemovedNodePerFrameXList"`
	RemovedNodePerFrameYList              [][]int32            `json:"RemovedNodePerFrameYList"`
	HeightChangedNodePerFrameXList        [][]int32            `json:"HeightChangedNodePerFrameXList"`
	HeightChangedNodePerFrameYList        [][]int32            `json:"HeightChangedNodePerFrameYList"`
	DrawBattleGizmo                       bool                 `json:"DrawBattleGizmo"`
	MovingArea                            *MovingArea          `json:"MovingArea"`
}

func (*GroundCommandActivateMovingArea) isGroundCommand() {}

func (v GroundCommandActivateMovingArea) MarshalJSON() ([]byte, error) {
	type alias GroundCommandActivateMovingArea
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "GroundCommandActivateMovingArea",
		alias:              alias(v),
	})
}
