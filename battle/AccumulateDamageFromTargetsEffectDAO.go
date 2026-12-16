package battle

import (
	"encoding/json"

	"github.com/arisu-archive/arona-flatbuffers/go/flatdata"
)

type AccumulateDamageFromTargetsEffectDAO struct {
	LogicEffectDAOBase
	LimitSourceStat                flatdata.StatType          `json:"LimitSourceStat"`
	LimitSourceStatPhase           StatPhase                  `json:"LimitSourceStatPhase"`
	LimitSourceStatRate            int64                      `json:"LimitSourceStatRate"`
	LimitAmount                    int64                      `json:"LimitAmount"`
	TargetLogicEffectGroupId       *string                    `json:"TargetLogicEffectGroupId"`
	AccumulateDamageActionType     AccumulateDamageActionType `json:"AccumulateDamageActionType"`
	AccumulateBulletTypeFilter     flatdata.BulletType        `json:"AccumulateBulletTypeFilter"`
	AccumulateDamageSideFilter     TargetSideId               `json:"AccumulateDamageSideFilter"`
	AccumulateTargetSideFilter     TargetSideId               `json:"AccumulateTargetSideFilter"`
	AccumulateRate                 int64                      `json:"AccumulateRate"`
	IsWriteWhenLogicExpired        bool                       `json:"IsWriteWhenLogicExpired"`
	IsWriteWhenLogicDispelled      bool                       `json:"IsWriteWhenLogicDispelled"`
	BlackboardKeyToWrite           *string                    `json:"BlackboardKeyToWrite"`
	BlackboardKeyType              BlackboardKeyType          `json:"BlackboardKeyType"`
	EndCondition                   flatdata.EndCondition      `json:"EndCondition"`
	EndConditionArgument           int32                      `json:"EndConditionArgument"`
	Dispellable                    bool                       `json:"Dispellable"`
	ExecuteLogicEffectGroupId01    *string                    `json:"ExecuteLogicEffectGroupId01"`
	ExecuteLogicEffectGroupId02    *string                    `json:"ExecuteLogicEffectGroupId02"`
	ExecuteLogicEffectGroupId03    *string                    `json:"ExecuteLogicEffectGroupId03"`
	ExecuteLogicEffectGroupId04    *string                    `json:"ExecuteLogicEffectGroupId04"`
	LimitSourceBlackboardKeyString *string                    `json:"LimitSourceBlackboardKeyString"`
	LimitSourceBlackboardKeyType   BlackboardKeyType          `json:"LimitSourceBlackboardKeyType"`
	LimitSourceBlackboardRate      int64                      `json:"LimitSourceBlackboardRate"`
	IsEndWhenReachLimit            bool                       `json:"IsEndWhenReachLimit"`
	ObjectLogicEffectGroupId       *string                    `json:"ObjectLogicEffectGroupId"`
}

func (*AccumulateDamageFromTargetsEffectDAO) isLogicEffectDAO() {}

func (v AccumulateDamageFromTargetsEffectDAO) MarshalJSON() ([]byte, error) {
	type alias AccumulateDamageFromTargetsEffectDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "AccumulateDamageFromTargetsEffectDAO",
		alias:              alias(v),
	})
}
