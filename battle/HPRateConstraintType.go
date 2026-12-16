package battle

type HPRateConstraintType int32

const (
	HPRateConstraintType_None    HPRateConstraintType = 0
	HPRateConstraintType_HPOver  HPRateConstraintType = 1
	HPRateConstraintType_HPUnder HPRateConstraintType = 2
)
