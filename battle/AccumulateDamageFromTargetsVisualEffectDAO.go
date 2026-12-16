package battle

type AccumulateDamageFromTargetsVisualEffectDAO struct {
	AccumulateRateStart int64           `json:"AccumulateRateStart"`
	AccumulateRateEnd   int64           `json:"AccumulateRateEnd"`
	StartEffect         VisualEffectDAO `json:"StartEffect"`
	LoopEffect          VisualEffectDAO `json:"LoopEffect"`
	EndEffect           VisualEffectDAO `json:"EndEffect"`
	RemovedEffect       VisualEffectDAO `json:"RemovedEffect"`
}
