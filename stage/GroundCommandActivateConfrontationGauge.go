package stage

import (
	"encoding/json"
)

type GroundCommandActivateConfrontationGauge struct {
	GroundCommandBase
	TargetCharacterSpawnCommandId    *string                            `json:"TargetCharacterSpawnCommandId"`
	MaxGaugeValue                    int64                              `json:"MaxGaugeValue"`
	StartGaugeValue                  int64                              `json:"StartGaugeValue"`
	CurrentGaugeValue                int64                              `json:"CurrentGaugeValue"`
	PortraitPathLeft                 *string                            `json:"PortraitPathLeft"`
	PortraitPathRight                *string                            `json:"PortraitPathRight"`
	HideDelayInSecond                float32                            `json:"HideDelayInSecond"`
	GaugeActivationDelayInFrame      int64                              `json:"GaugeActivationDelayInFrame"`
	DivideGaugeMagnificationSettings []*DivideGaugeMagnificationSetting `json:"DivideGaugeMagnificationSettings"`
	ApplySkillSettings               []*ApplySkillSetting               `json:"ApplySkillSettings"`
}

func (*GroundCommandActivateConfrontationGauge) isGroundCommand() {}

func (v GroundCommandActivateConfrontationGauge) MarshalJSON() ([]byte, error) {
	type alias GroundCommandActivateConfrontationGauge
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "GroundCommandActivateConfrontationGauge",
		alias:              alias(v),
	})
}
