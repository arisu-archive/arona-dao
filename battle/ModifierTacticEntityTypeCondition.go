package battle

import (
	"github.com/arisu-archive/arona-flatbuffers/go/flatdata"
)

type ModifierTacticEntityTypeCondition struct {
	TacticEntityTypeList []flatdata.TacticEntityType `json:"TacticEntityTypeList"`
}
