package battle

import (
	"github.com/arisu-archive/arona-flatbuffers/go/flatdata"
)

type LogicEffectDAO interface {
	isLogicEffectDAO()
}

type LogicEffectDAOBase struct {
	Level                           int32                        `json:"Level"`
	GroupId                         *string                      `json:"GroupId"`
	Category                        flatdata.LogicEffectCategory `json:"Category"`
	TemplateId                      *string                      `json:"TemplateId"`
	Channel                         int32                        `json:"Channel"`
	ApplyRate                       int64                        `json:"ApplyRate"`
	CommonVisualId                  *string                      `json:"CommonVisualId"`
	CommonVisualHash                uint32                       `json:"CommonVisualHash"`
	PriorityWhenSameFrame           int32                        `json:"PriorityWhenSameFrame"`
	CanApplyTSAInteractingCharacter bool                         `json:"CanApplyTSAInteractingCharacter"`
	CanApplyNotAliveTarget          bool                         `json:"CanApplyNotAliveTarget"`
}
