package battle

type HPRateConstraint struct {
	ConstraintType HPRateConstraintType `json:"ConstraintType"`
	HPRate         int32                `json:"HPRate"`
}

func (HPRateConstraint) MemoryPackUnmanaged() {}
