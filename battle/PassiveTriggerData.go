package battle

type PassiveTriggerData struct {
	Event               PassiveTriggerEvent `json:"Event"`
	Parameters          *string             `json:"Parameters"`
	ConditionExpression *string             `json:"ConditionExpression"`
	TriggerRate         int32               `json:"TriggerRate"`
	EchelonConstraint   EchelonConstraint   `json:"EchelonConstraint"`
}
