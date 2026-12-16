package battle

type AreaTransformTypes int32

const (
	AreaTransformTypes_None                     AreaTransformTypes = 0
	AreaTransformTypes_RadiusIncrement          AreaTransformTypes = 1
	AreaTransformTypes_RadiusDecrement          AreaTransformTypes = 2
	AreaTransformTypes_ObbCenterIncrement       AreaTransformTypes = 3
	AreaTransformTypes_ObbCenterDecrement       AreaTransformTypes = 4
	AreaTransformTypes_FanClockWise             AreaTransformTypes = 5
	AreaTransformTypes_FanCounterClockWise      AreaTransformTypes = 6
	AreaTransformTypes_FanClockwiseRound        AreaTransformTypes = 7
	AreaTransformTypes_FanCounterClockwiseRound AreaTransformTypes = 8
)
