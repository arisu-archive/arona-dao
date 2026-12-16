package battle

type AbilityActivateTag int32

const (
	AbilityActivateTag_None          AbilityActivateTag = 0
	AbilityActivateTag_ActionStart   AbilityActivateTag = 1
	AbilityActivateTag_ActionRelease AbilityActivateTag = 2
	AbilityActivateTag_ActionEnd     AbilityActivateTag = 4
)
