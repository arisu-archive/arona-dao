package battle

import (
	"encoding/json"

	"github.com/arisu-archive/arona-flatbuffers/go/flatdata"
)

type StatValueDamageModifierDAO struct {
	SkillAbilityModifierDAOBase
	StatType            flatdata.StatType `json:"StatType"`
	MinStatValue        int64             `json:"MinStatValue"`
	MaxStatValue        int64             `json:"MaxStatValue"`
	MinDamageMultiplier int64             `json:"MinDamageMultiplier"`
	MaxDamageMultiplier int64             `json:"MaxDamageMultiplier"`
}

func (*StatValueDamageModifierDAO) isSkillAbilityModifierDAO() {}

func (v StatValueDamageModifierDAO) MarshalJSON() ([]byte, error) {
	type alias StatValueDamageModifierDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "StatValueDamageModifierDAO",
		alias:              alias(v),
	})
}
