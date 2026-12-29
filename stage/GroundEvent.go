package stage

type GroundEvent struct {
	EventName  *string                 `json:"EventName"`
	Operator   GroundEventOperatorType `json:"Operator"`
	Conditions []GroundCondition       `json:"Conditions"`
	Commands   []GroundCommand         `json:"Commands"`
}
