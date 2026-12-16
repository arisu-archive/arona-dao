package battle

type TargetSideId int32

const (
	TargetSideId_None             TargetSideId = 0
	TargetSideId_Self             TargetSideId = 2
	TargetSideId_Ally_Except_Self TargetSideId = 4
	TargetSideId_Ally             TargetSideId = 6
	TargetSideId_Enemy            TargetSideId = 8
	TargetSideId_Self_or_Enemy    TargetSideId = 10
	TargetSideId_All_Except_Self  TargetSideId = 12
	TargetSideId_Ally_or_Enemy    TargetSideId = 14
	TargetSideId_Neutral          TargetSideId = 16
	TargetSideId_Self_or_Neutral  TargetSideId = 18
	TargetSideId_Ally_or_Neutral  TargetSideId = 22
	TargetSideId_Enemy_or_Neutral TargetSideId = 24
	TargetSideId_ALL              TargetSideId = 2147483647
)
