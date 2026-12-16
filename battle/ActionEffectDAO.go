package battle

type ActionEffectDAO struct {
	Frame       int32              `json:"Frame"`
	TriggerTag  AbilityActivateTag `json:"TriggerTag"`
	StartEffect VisualEffectDAO    `json:"StartEffect"`
}
