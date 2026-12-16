package battle

import (
	"github.com/arisu-archive/arona-flatbuffers/go/flatdata"
)

type TacticRangeConstraint struct {
	TacticRanges []flatdata.TacticRange `json:"TacticRanges"`
	IncludeType  IncludeType            `json:"IncludeType"`
}
