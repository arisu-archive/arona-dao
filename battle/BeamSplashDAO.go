package battle

type BeamSplashDAO struct {
	Phase                BeamPhase                `json:"Phase"`
	AreaSpawner          *AreaSpawnerDAO          `json:"AreaSpawner"`
	SkillEntitySpawner   *SkillEntitySpawnerDAO   `json:"SkillEntitySpawner"`
	TargetAttachedEntity *TargetAttachedEntityDAO `json:"TargetAttachedEntity"`
}
