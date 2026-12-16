package battle

import (
	"encoding/json"
)

type NormalAttackSkillActionDAO struct {
	NewSkillActionDAOBase
	ExclusiveIngInvokerDirectionOverride              SpawnDirectionTypes                `json:"ExclusiveIngInvokerDirectionOverride"`
	ExclusiveIngInvokerDirectionOverrideWorldPosition Vector2                            `json:"ExclusiveIngInvokerDirectionOverrideWorldPosition"`
	DistributeType                                    SkillToTargetDistributeType        `json:"DistributeType"`
	UseFixedNormalAttackFrameRate                     bool                               `json:"UseFixedNormalAttackFrameRate"`
	FixedNormalAttackFrameRateValues                  []*FixedNormalAttackSpeedFrameData `json:"FixedNormalAttackFrameRateValues"`
	AnimationFrames                                   []*ExtraFrameData                  `json:"AnimationFrames"`
	ShotFrames                                        []*SkillEntityTimelineDAO          `json:"ShotFrames"`
	PhaseData                                         *NormalAttackPhaseDAO              `json:"PhaseData"`
}

func (*NormalAttackSkillActionDAO) isNewSkillActionDAO() {}

func (*NormalAttackSkillActionDAO) isSkillLogicDAO() {}

func (v NormalAttackSkillActionDAO) MarshalJSON() ([]byte, error) {
	type alias NormalAttackSkillActionDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "NormalAttackSkillActionDAO",
		alias:              alias(v),
	})
}
