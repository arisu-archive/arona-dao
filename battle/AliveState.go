package battle

type AliveState int32

const (
	AliveState_All          AliveState = -1
	AliveState_None         AliveState = 0
	AliveState_Alive        AliveState = 1
	AliveState_Dying        AliveState = 2
	AliveState_AliveOrDying AliveState = 3
	AliveState_Dead         AliveState = 4
	AliveState_AliveOrDead  AliveState = 5
	AliveState_DeadOrDying  AliveState = 6
)
