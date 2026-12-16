package battle

type AreaEntityDAO interface {
	isAreaEntityDAO()
}

type AreaEntityDAOBase struct {
	SkillEntityDAOBase
	AttachTarget                     bool                  `json:"AttachTarget"`
	AllowDuplicateHit                bool                  `json:"AllowDuplicateHit"`
	RemoveEntityIfSkillCancel        bool                  `json:"RemoveEntityIfSkillCancel"`
	Duration                         int32                 `json:"Duration"`
	RotateEntityDirectionEveryFrame  bool                  `json:"RotateEntityDirectionEveryFrame"`
	ApplyOffsetRotateEntityDirection bool                  `json:"ApplyOffsetRotateEntityDirection"`
	MovingAreaOption                 MovingAreaOptions     `json:"MovingAreaOption"`
	HitFrames                        []int32               `json:"HitFrames"`
	CollisionProperty                AreaCollisionProperty `json:"CollisionProperty"`
	CheckBlockHit                    bool                  `json:"CheckBlockHit"`
	AreaAbilities                    []SkillAbilityDAO     `json:"AreaAbilities"`
	HitCheckCouplingKey              *string               `json:"HitCheckCouplingKey"`
}
