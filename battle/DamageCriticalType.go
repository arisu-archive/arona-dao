package battle

type DamageCriticalType int32

const (
	DamageCriticalType_None   DamageCriticalType = 0
	DamageCriticalType_Never  DamageCriticalType = 1
	DamageCriticalType_Check  DamageCriticalType = 2
	DamageCriticalType_Always DamageCriticalType = 3
)
