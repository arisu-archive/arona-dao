package battle

import (
	"github.com/arisu-archive/arona-flatbuffers/go/flatdata"
)

type TacticEntityConstraint struct {
	TacticEntity flatdata.TacticEntityType `json:"TacticEntity"`
	IncludeType  IncludeType               `json:"IncludeType"`
}

func (TacticEntityConstraint) MemoryPackUnmanaged() {}
