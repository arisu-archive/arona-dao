package battle

import (
	"github.com/arisu-archive/arona-flatbuffers/go/flatdata"
)

type ImmuneInvokerLogicEffectIdCondtionEffectDAO struct {
	ImmuneEffectBaseDAO
	ImmuneSkillType         *string           `json:"ImmuneSkillType"`
	ImmuneCategory          *string           `json:"ImmuneCategory"`
	CheckLogicEffectGroupId *string           `json:"CheckLogicEffectGroupId"`
	FloaterType             flatdata.FontType `json:"FloaterType"`
}
