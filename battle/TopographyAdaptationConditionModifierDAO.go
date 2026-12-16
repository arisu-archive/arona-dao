package battle

import (
	"encoding/json"

	"github.com/arisu-archive/arona-flatbuffers/go/flatdata"
)

type TopographyAdaptationConditionModifierDAO struct {
	SkillAbilityModifierDAOBase
	Topography           flatdata.StageTopography       `json:"Topography"`
	TopographyAdaptation flatdata.TerrainAdaptationStat `json:"TopographyAdaptation"`
	IncludeType          IncludeType                    `json:"IncludeType"`
}

func (*TopographyAdaptationConditionModifierDAO) isSkillAbilityModifierDAO() {}

func (v TopographyAdaptationConditionModifierDAO) MarshalJSON() ([]byte, error) {
	type alias TopographyAdaptationConditionModifierDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "TopographyAdaptationConditionModifierDAO",
		alias:              alias(v),
	})
}
