package battle

import (
	"encoding/json"
)

type BeamEntityDAO struct {
	SkillEntityDAOBase
	DestinationType                      SpawnPositionTypes     `json:"DestinationType"`
	DestinationWorldPosition             Vector2                `json:"DestinationWorldPosition"`
	DestinationPositionOffset            Vector2                `json:"DestinationPositionOffset"`
	DestinationPositionRandomOffsetRange int32                  `json:"DestinationPositionRandomOffsetRange"`
	DestinationOffsetDirectionType       SpawnDirectionTypes    `json:"DestinationOffsetDirectionType"`
	ObbWidth                             int64                  `json:"ObbWidth"`
	ExpansionDuration                    int64                  `json:"ExpansionDuration"`
	KeepingDuration                      int64                  `json:"KeepingDuration"`
	ExtinctionDuration                   int64                  `json:"ExtinctionDuration"`
	ExtinctionHeadRate                   int64                  `json:"ExtinctionHeadRate"`
	ExtinctionTailRate                   int64                  `json:"ExtinctionTailRate"`
	Piercing                             bool                   `json:"Piercing"`
	FollowSpawnEntity                    bool                   `json:"FollowSpawnEntity"`
	FollowTargetEntity                   bool                   `json:"FollowTargetEntity"`
	ApplyAbilityOnlyTarget               bool                   `json:"ApplyAbilityOnlyTarget"`
	ApplyAbilityToHitTargetMaxCount      int32                  `json:"ApplyAbilityToHitTargetMaxCount"`
	IntervalAbilities                    []*BeamAbilityFrameDAO `json:"IntervalAbilities"`
	TimelineAbilities                    []*BeamAbilityFrameDAO `json:"TimelineAbilities"`
	Splashes                             []*BeamSplashDAO       `json:"Splashes"`
	ChainBeams                           []*ChainBeamDAO        `json:"ChainBeams"`
	RemoveEntityIfSkillCancel            bool                   `json:"RemoveEntityIfSkillCancel"`
}

func (*BeamEntityDAO) isSkillEntityDAO() {}

func (v BeamEntityDAO) MarshalJSON() ([]byte, error) {
	type alias BeamEntityDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "BeamEntityDAO",
		alias:              alias(v),
	})
}
