package battle

type EntityInCircleCondition struct {
	RangeMin        int32            `json:"RangeMin"`
	RangeMax        int32            `json:"RangeMax"`
	BaseEntity      BaseEntityType   `json:"BaseEntity"`
	ApplyEntityType TargetEntityType `json:"ApplyEntityType"`
}
