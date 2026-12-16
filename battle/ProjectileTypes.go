package battle

type ProjectileTypes int32

const (
	ProjectileTypes_None            ProjectileTypes = 0
	ProjectileTypes_TargetCharacter ProjectileTypes = 1
	ProjectileTypes_TargetPosition  ProjectileTypes = 2
	ProjectileTypes_Nontarget       ProjectileTypes = 3
	ProjectileTypes_Max             ProjectileTypes = 4
)
