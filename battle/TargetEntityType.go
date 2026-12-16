package battle

type TargetEntityType int32

const (
	TargetEntityType_None                 TargetEntityType = 0
	TargetEntityType_Character_Except_TSS TargetEntityType = 1
	TargetEntityType_Obstacle             TargetEntityType = 2
	TargetEntityType_TSS                  TargetEntityType = 4
	TargetEntityType_Character            TargetEntityType = 5
	TargetEntityType_Supporter            TargetEntityType = 8
)
