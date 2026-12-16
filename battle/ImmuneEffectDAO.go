package battle

import (
	"encoding/json"

	"github.com/arisu-archive/arona-flatbuffers/go/flatdata"
)

type ImmuneEffectDAO struct {
	ImmuneEffectBaseDAO
	TargetLogicEffectTemplateId00 *string           `json:"TargetLogicEffectTemplateId00"`
	TargetLogicEffectTemplateId01 *string           `json:"TargetLogicEffectTemplateId01"`
	TargetLogicEffectTemplateId02 *string           `json:"TargetLogicEffectTemplateId02"`
	TargetLogicEffectTemplateId03 *string           `json:"TargetLogicEffectTemplateId03"`
	TargetLogicEffectTemplateId04 *string           `json:"TargetLogicEffectTemplateId04"`
	TargetLogicEffectTemplateId05 *string           `json:"TargetLogicEffectTemplateId05"`
	TargetLogicEffectTemplateId06 *string           `json:"TargetLogicEffectTemplateId06"`
	TargetLogicEffectTemplateId07 *string           `json:"TargetLogicEffectTemplateId07"`
	TargetLogicEffectTemplateId08 *string           `json:"TargetLogicEffectTemplateId08"`
	TargetLogicEffectTemplateId09 *string           `json:"TargetLogicEffectTemplateId09"`
	TargetLogicEffectTemplateId10 *string           `json:"TargetLogicEffectTemplateId10"`
	TargetLogicEffectTemplateId11 *string           `json:"TargetLogicEffectTemplateId11"`
	TargetLogicEffectTemplateId12 *string           `json:"TargetLogicEffectTemplateId12"`
	FloaterType                   flatdata.FontType `json:"FloaterType"`
}

func (*ImmuneEffectDAO) isLogicEffectDAO() {}

func (v ImmuneEffectDAO) MarshalJSON() ([]byte, error) {
	type alias ImmuneEffectDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "ImmuneEffectDAO",
		alias:              alias(v),
	})
}
