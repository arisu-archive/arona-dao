package stage

type LimitBreakGaugeGainTrigger int32

const (
	LimitBreakGaugeGainTrigger_Invalid                LimitBreakGaugeGainTrigger = 0
	LimitBreakGaugeGainTrigger_PerDamagingTotalSum    LimitBreakGaugeGainTrigger = 10
	LimitBreakGaugeGainTrigger_PerDamagingRealSum     LimitBreakGaugeGainTrigger = 11
	LimitBreakGaugeGainTrigger_PerDamagingAbsorbedSum LimitBreakGaugeGainTrigger = 12
	LimitBreakGaugeGainTrigger_PerDamagedTotalSum     LimitBreakGaugeGainTrigger = 30
	LimitBreakGaugeGainTrigger_PerDamagedRealSum      LimitBreakGaugeGainTrigger = 31
	LimitBreakGaugeGainTrigger_PerDamagedAbsorbedSum  LimitBreakGaugeGainTrigger = 32
	LimitBreakGaugeGainTrigger_PerKilled              LimitBreakGaugeGainTrigger = 50
	LimitBreakGaugeGainTrigger_PerKilling             LimitBreakGaugeGainTrigger = 80
)
