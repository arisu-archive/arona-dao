package battle

type NewSkillActionDAO interface {
	isNewSkillActionDAO()
}

type NewSkillActionDAOBase struct {
	SkillLogicDAOBase
	Range                          int32                  `json:"Range"`
	Angle                          int32                  `json:"Angle"`
	MinRange                       int32                  `json:"MinRange"`
	CheckCanUseSkillPoint          bool                   `json:"CheckCanUseSkillPoint"`
	IsWeaponMountAfterSkill        bool                   `json:"IsWeaponMountAfterSkill"`
	IsWeaponUnmountUseSkill        bool                   `json:"IsWeaponUnmountUseSkill"`
	InvokerDirection               SpawnDirectionTypes    `json:"InvokerDirection"`
	InvokerDirectionWorldPosition  Vector2                `json:"InvokerDirectionWorldPosition"`
	RootMotionMoveData             RootMotionMoveBaseDAO  `json:"RootMotionMoveData"`
	SkipAttackEnterAfterRootMotion bool                   `json:"SkipAttackEnterAfterRootMotion"`
	MainEntityData                 SkillEntityDAO         `json:"MainEntityData"`
	TargetSortRule                 TargetSortRule         `json:"TargetSortRule"`
	EssentialCandidateRule         EssentialCandidateRule `json:"EssentialCandidateRule"`
	OptionalCandidateRule          OptionalCandidateRule  `json:"OptionalCandidateRule"`
	AutoUseRule                    AutoUseRuleDAO         `json:"AutoUseRule"`
	Duration                       int32                  `json:"Duration"`
}
