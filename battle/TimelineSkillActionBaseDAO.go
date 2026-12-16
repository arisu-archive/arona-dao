package battle

type TimelineSkillActionBaseDAO interface {
	isTimelineSkillActionBaseDAO()
}

type TimelineSkillActionBaseDAOBase struct {
	NewSkillActionDAOBase
	DistributeType                      SkillToTargetDistributeType `json:"DistributeType"`
	RotateTurretOnly                    bool                        `json:"RotateTurretOnly"`
	RotateTurretDirectionTargetTracking bool                        `json:"RotateTurretDirectionTargetTracking"`
	RotatingTurretFrameMin              int32                       `json:"RotatingTurretFrameMin"`
	RotatingTurretFrameMax              int32                       `json:"RotatingTurretFrameMax"`
	RotateInvokerDirectionEveryFrame    bool                        `json:"RotateInvokerDirectionEveryFrame"`
	EntityTimeline                      []*ExSkillEntityTimelineDAO `json:"EntityTimeline"`
}
