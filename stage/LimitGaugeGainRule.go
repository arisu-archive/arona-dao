package stage

type LimitGaugeGainRule struct {
	Trigger    LimitBreakGaugeGainTrigger `json:"Trigger"`
	GaugeGain  int64                      `json:"GaugeGain"`
	Parameter0 int64                      `json:"Parameter0"`
	Parameter1 int64                      `json:"Parameter1"`
}
