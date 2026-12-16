package battle

type CountConstraint struct {
	Count        int32            `json:"Count"`
	DiffOperator DiffOperatorType `json:"DiffOperator"`
}

func (CountConstraint) MemoryPackUnmanaged() {}
