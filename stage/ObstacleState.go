package stage

type ObstacleState int32

const (
	ObstacleState_Pre     ObstacleState = 0
	ObstacleState_Idle    ObstacleState = 1
	ObstacleState_Destroy ObstacleState = 2
	ObstacleState_Retreat ObstacleState = 3
	ObstacleState_Remain  ObstacleState = 4
	ObstacleState_Remove  ObstacleState = 5
)
