package battle

import (
	"encoding/json"

	"github.com/arisu-archive/arona-flatbuffers/go/flatdata"
)

type ImmuneGeneralEffectDAO struct {
	ImmuneEffectBaseDAO
	ImmuneSkillType         *string           `json:"ImmuneSkillType"`
	ImmuneCategory          *string           `json:"ImmuneCategory"`
	FloaterType             flatdata.FontType `json:"FloaterType"`
	ExceptLogicTemplateId00 *string           `json:"ExceptLogicTemplateId00"`
	ExceptLogicTemplateId01 *string           `json:"ExceptLogicTemplateId01"`
	ExceptLogicTemplateId02 *string           `json:"ExceptLogicTemplateId02"`
	ExceptLogicTemplateId03 *string           `json:"ExceptLogicTemplateId03"`
	ExceptLogicTemplateId04 *string           `json:"ExceptLogicTemplateId04"`
	ExceptLogicTemplateId05 *string           `json:"ExceptLogicTemplateId05"`
	ExceptLogicGroupId00    *string           `json:"ExceptLogicGroupId00"`
	ExceptLogicGroupId01    *string           `json:"ExceptLogicGroupId01"`
	ExceptLogicGroupId02    *string           `json:"ExceptLogicGroupId02"`
	ExceptLogicGroupId03    *string           `json:"ExceptLogicGroupId03"`
	ExceptLogicGroupId04    *string           `json:"ExceptLogicGroupId04"`
	ExceptLogicGroupId05    *string           `json:"ExceptLogicGroupId05"`
}

func (*ImmuneGeneralEffectDAO) isLogicEffectDAO() {}

func (v ImmuneGeneralEffectDAO) MarshalJSON() ([]byte, error) {
	type alias ImmuneGeneralEffectDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "ImmuneGeneralEffectDAO",
		alias:              alias(v),
	})
}
