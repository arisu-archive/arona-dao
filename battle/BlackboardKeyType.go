package battle

type BlackboardKeyType int32

const (
	BlackboardKeyType_Invalid           BlackboardKeyType = 0
	BlackboardKeyType_Global            BlackboardKeyType = 1
	BlackboardKeyType_PerOwner          BlackboardKeyType = 2
	BlackboardKeyType_PerTarget         BlackboardKeyType = 3
	BlackboardKeyType_PerOwnerPerTarget BlackboardKeyType = 4
)
