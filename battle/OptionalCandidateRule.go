package battle

type OptionalCandidateRule struct {
	IgnoreUntargetable      bool                    `json:"IgnoreUntargetable"`
	AliveState              AliveState              `json:"AliveState"`
	SchoolConstraint        SchoolConstraint        `json:"SchoolConstraint"`
	PersonalityIdConstraint PersonalityIdConstraint `json:"PersonalityIdConstraint"`
	WeaponConstraint        WeaponConstraint        `json:"WeaponConstraint"`
	SquadTypeConstraint     SquadTypeConstraint     `json:"SquadTypeConstraint"`
	AdaptationConstraint    AdaptationConstraint    `json:"AdaptationConstraint"`
	BulletConstraint        BulletConstraint        `json:"BulletConstraint"`
	TacticRangeConstraint   TacticRangeConstraint   `json:"TacticRangeConstraint"`
	TagConstraint           TagConstraint           `json:"TagConstraint"`
	CoverState              CoverState              `json:"CoverState"`
	HPRateConstraint        HPRateConstraint        `json:"HPRateConstraint"`
	TacticRoleConstraint    TacticRoleConstraint    `json:"TacticRoleConstraint"`
	SpawnSourceConstraint   SpawnSourceConstraint   `json:"SpawnSourceConstraint"`
	BlackboardConstraint    BlackboardConstraint    `json:"BlackboardConstraint"`
}
