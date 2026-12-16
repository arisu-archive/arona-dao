package battle

type SummonEntityDAO interface {
	isSummonEntityDAO()
}

type SummonEntityDAOBase struct {
	SkillEntityDAOBase
	UniqueName                  *string                `json:"UniqueName"`
	AngleOffset                 float32                `json:"AngleOffset"`
	Duration                    int32                  `json:"Duration"`
	DestroyAlreadyExist         bool                   `json:"DestroyAlreadyExist"`
	InitialAreaSpawnerEntity    *AreaSpawnerDAO        `json:"InitialAreaSpawnerEntity"`
	InitialEntitySpawner        *SkillEntitySpawnerDAO `json:"InitialEntitySpawner"`
	SpawnSameGridLayerAsInvoker bool                   `json:"SpawnSameGridLayerAsInvoker"`
	SummonAsEnemy               bool                   `json:"SummonAsEnemy"`
	MovingAreaOption            MovingAreaOptions      `json:"MovingAreaOption"`
}
