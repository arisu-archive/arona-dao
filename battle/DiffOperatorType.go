package battle

type DiffOperatorType int32

const (
	DiffOperatorType_None           DiffOperatorType = 0
	DiffOperatorType_GreaterOrEqual DiffOperatorType = 1
	DiffOperatorType_LessOrEqual    DiffOperatorType = 2
	DiffOperatorType_Equal          DiffOperatorType = 3
	DiffOperatorType_NotEqual       DiffOperatorType = 4
)
