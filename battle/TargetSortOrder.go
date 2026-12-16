package battle

type TargetSortOrder int32

const (
	TargetSortOrder_None         TargetSortOrder = 0
	TargetSortOrder_Highest      TargetSortOrder = 1
	TargetSortOrder_Lowest       TargetSortOrder = 2
	TargetSortOrder_Random       TargetSortOrder = 3
	TargetSortOrder_CyclicRandom TargetSortOrder = 4
)
