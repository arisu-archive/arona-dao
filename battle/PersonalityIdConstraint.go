package battle

type PersonalityIdConstraint struct {
	IncludeType    IncludeType `json:"IncludeType"`
	PersonalityIds []int64     `json:"PersonalityIds"`
}
