package battle

import (
	"encoding/json"
)

type FixedFrameNontargetProjectileEntityDAOBase struct {
	FixedFrameProjectileEntityDAOBase
	AngleOffset                    int32                      `json:"AngleOffset"`
	ExpireDistance                 int64                      `json:"ExpireDistance"`
	Piercing                       bool                       `json:"Piercing"`
	MaxPiercingCount               int32                      `json:"MaxPiercingCount"`
	BounceCheckTiming              BounceConditionCheckTiming `json:"BounceCheckTiming"`
	BounceConditionCheckFixedDelay int32                      `json:"BounceConditionCheckFixedDelay"`
	BounceCondition                NontargetBounceCondition   `json:"BounceCondition"`
	BounceEntity                   SkillEntityDAO             `json:"BounceEntity"`
}

type FixedFrameNontargetProjectileEntityDAO struct {
	FixedFrameNontargetProjectileEntityDAOBase
}

func (*FixedFrameNontargetProjectileEntityDAO) isFixedFrameProjectileEntityDAO() {}

func (*FixedFrameNontargetProjectileEntityDAO) isSkillEntityDAO() {}

func (v FixedFrameNontargetProjectileEntityDAO) MarshalJSON() ([]byte, error) {
	type alias FixedFrameNontargetProjectileEntityDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "FixedFrameNontargetProjectileEntityDAO",
		alias:              alias(v),
	})
}
