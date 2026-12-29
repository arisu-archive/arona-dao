package stage

type AreaTargetType int32

const (
	AreaTargetType_Player                AreaTargetType = 0
	AreaTargetType_Enemy                 AreaTargetType = 1
	AreaTargetType_Anyone                AreaTargetType = 2
	AreaTargetType_EnemySpawnTemplateId  AreaTargetType = 3
	AreaTargetType_PlayerAll             AreaTargetType = 4
	AreaTargetType_PlayerSpawnTemplateId AreaTargetType = 5
)
