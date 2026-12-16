package battle

import (
	"github.com/arisu-archive/arona-flatbuffers/go/flatdata"
)

type AuraProcedureDAO struct {
	Trigger                  AuraProcedureTriggerType            `json:"Trigger"`
	ConditionLogicalOperator flatdata.MultipleConditionCheckType `json:"ConditionLogicalOperator"`
	ConditionList            []AuraProcedureConditionDAO         `json:"ConditionList"`
	CommandList              []AuraProcedureCommandDAO           `json:"CommandList"`
}
