package battle

type BlackboardConstraint struct {
	KeyType   BlackboardKeyType `json:"KeyType"`
	KeyString *string           `json:"KeyString"`
}
