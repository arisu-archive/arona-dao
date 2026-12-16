package battle

type ForceMoveType int32

const (
	ForceMoveType_None             ForceMoveType = 0
	ForceMoveType_ToTarget         ForceMoveType = 1
	ForceMoveType_FromTarget       ForceMoveType = 2
	ForceMoveType_EntityDirection  ForceMoveType = 3
	ForceMoveType_TeamDirection    ForceMoveType = 4
	ForceMoveType_InvokerDirection ForceMoveType = 5
)
