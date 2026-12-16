package battle

import (
	"github.com/arisu-archive/arona-flatbuffers/go/flatdata"
)

type PositionSetting struct {
	PositionSource            EffectPositionSource `json:"PositionSource"`
	BoneName                  flatdata.EffectBone  `json:"BoneName"`
	BoneNameCustom            *string              `json:"BoneNameCustom"`
	WorldPosition             Vector3              `json:"WorldPosition"`
	PositionOffset            Vector3              `json:"PositionOffset"`
	RandomPositionOffsetMin   Vector3              `json:"RandomPositionOffsetMin"`
	RandomPositionOffsetMax   Vector3              `json:"RandomPositionOffsetMax"`
	AlignRotationOffset       Vector3              `json:"AlignRotationOffset"`
	AlignDirection            AlignDirection       `json:"AlignDirection"`
	IsAttachToTarget          bool                 `json:"IsAttachToTarget"`
	IsKeepDirectionUnchanged  bool                 `json:"IsKeepDirectionUnchanged"`
	UpdateDirectionEveryFrame bool                 `json:"UpdateDirectionEveryFrame"`
}
