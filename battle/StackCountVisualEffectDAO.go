package battle

type StackCountVisualEffectDAO struct {
	StackCount  int32           `json:"StackCount"`
	StackEffect VisualEffectDAO `json:"StackEffect"`
}
