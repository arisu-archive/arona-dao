package battle

type ComparisonOperator int32

const (
	ComparisonOperator_Equal          ComparisonOperator = 0
	ComparisonOperator_NotEqual       ComparisonOperator = 1
	ComparisonOperator_Less           ComparisonOperator = 2
	ComparisonOperator_LessOrEqual    ComparisonOperator = 3
	ComparisonOperator_Greater        ComparisonOperator = 4
	ComparisonOperator_GreaterOrEqual ComparisonOperator = 5
)
