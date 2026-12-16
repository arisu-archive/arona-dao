package battle

type MovingAreaOptions int32

const (
	MovingAreaOptions_None                              MovingAreaOptions = 0
	MovingAreaOptions_FixedAim                          MovingAreaOptions = 1
	MovingAreaOptions_CheckSpawnPositionOutOfMovingArea MovingAreaOptions = 2
)
