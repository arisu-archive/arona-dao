package battle

import (
	"encoding/json"

	"github.com/arisu-archive/arona-flatbuffers/go/flatdata"
)

type ChangeStatByGaugeEnergyEffectDAO struct {
	LogicEffectDAOBase
	CheckStartGaugeEnergyRatio int64             `json:"CheckStartGaugeEnergyRatio"`
	CheckEndGaugeEnergyRatio   int64             `json:"CheckEndGaugeEnergyRatio"`
	StatType                   flatdata.StatType `json:"StatType"`
	StartChangeStatBaseAmount  int64             `json:"StartChangeStatBaseAmount"`
	EndChangeStatBaseAmount    int64             `json:"EndChangeStatBaseAmount"`
	StartChangeStatCoefficient int64             `json:"StartChangeStatCoefficient"`
	EndChangeStatCoefficient   int64             `json:"EndChangeStatCoefficient"`
	Dispellable                bool              `json:"Dispellable"`
	Duration                   int64             `json:"duration"`
}

func (*ChangeStatByGaugeEnergyEffectDAO) isLogicEffectDAO() {}

func (v ChangeStatByGaugeEnergyEffectDAO) MarshalJSON() ([]byte, error) {
	type alias ChangeStatByGaugeEnergyEffectDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "ChangeStatByGaugeEnergyEffectDAO",
		alias:              alias(v),
	})
}
