package stage

type MovingArea struct {
	WalkableMovingAreaList                []Shape          `json:"WalkableMovingAreaList"`
	PreviousWalkableMovingAreaList        []Shape          `json:"PreviousWalkableMovingAreaList"`
	ConnectedSpawnPointList               []SpawnPointBase `json:"ConnectedSpawnPointList"`
	AddedNodePerFrameXList                [][]int32        `json:"AddedNodePerFrameXList"`
	AddedNodePerFrameYList                [][]int32        `json:"AddedNodePerFrameYList"`
	RemovedNodePerFrameXList              [][]int32        `json:"RemovedNodePerFrameXList"`
	RemovedNodePerFrameYList              [][]int32        `json:"RemovedNodePerFrameYList"`
	HeightChangedNodePerFrameXList        [][]int32        `json:"HeightChangedNodePerFrameXList"`
	HeightChangedNodePerFrameYList        [][]int32        `json:"HeightChangedNodePerFrameYList"`
	Position2D                            Vector2          `json:"Position2D"`
	Direction2D                           Vector2          `json:"Direction2D"`
	Height                                float32          `json:"Height"`
	PreviousHeight                        float32          `json:"PreviousHeight"`
	InitialPosition2D                     Vector2          `json:"InitialPosition2D"`
	InitialDirection2D                    Vector2          `json:"InitialDirection2D"`
	InitialHeight                         float32          `json:"InitialHeight"`
	ApplyCumulativeHeight                 bool             `json:"ApplyCumulativeHeight"`
	RestoreHeightWhenOutOfArea            bool             `json:"RestoreHeightWhenOutOfArea"`
	MoveAirUnit                           bool             `json:"MoveAirUnit"`
	MoveCameraRail                        bool             `json:"MoveCameraRail"`
	KeepCameraRailPointDirectionUnchanged bool             `json:"KeepCameraRailPointDirectionUnchanged"`
}
