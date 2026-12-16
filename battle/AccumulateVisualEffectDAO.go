package battle

type AccumulateVisualEffectDAO struct {
	AccumulateRateStart  int64           `json:"AccumulateRateStart"`
	AccumulateRateEnd    int64           `json:"AccumulateRateEnd"`
	AccumulateEffect     VisualEffectDAO `json:"AccumulateEffect"`
	AccumulateLoopEffect VisualEffectDAO `json:"AccumulateLoopEffect"`
}
