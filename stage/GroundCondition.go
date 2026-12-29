package stage

type GroundCondition interface {
	isGroundCondition()
}

type GroundConditionBase struct {
	ConditionID *string `json:"ConditionID"`
}
