package battle

type LogicEffectVisualDAO struct {
	LogicEffectName                       *string                                       `json:"LogicEffectName"`
	StartEffect                           VisualEffectDAO                               `json:"StartEffect"`
	LoopEffect                            VisualEffectDAO                               `json:"LoopEffect"`
	EndEffect                             VisualEffectDAO                               `json:"EndEffect"`
	RemovedEffect                         VisualEffectDAO                               `json:"RemovedEffect"`
	ApplyEffect                           VisualEffectDAO                               `json:"ApplyEffect"`
	StackCountEffectList                  []*StackCountVisualEffectDAO                  `json:"StackCountEffectList"`
	AccumulateEffectList                  []*AccumulateVisualEffectDAO                  `json:"AccumulateEffectList"`
	AccumulateDamageFromTargetsEffectList []*AccumulateDamageFromTargetsVisualEffectDAO `json:"AccumulateDamageFromTargetsEffectList"`
}
