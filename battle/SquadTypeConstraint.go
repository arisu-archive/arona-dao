package battle

import (
	"github.com/arisu-archive/arona-flatbuffers/go/flatdata"
)

type SquadTypeConstraint struct {
	SquadType   flatdata.SquadType `json:"SquadType"`
	IncludeType IncludeType        `json:"IncludeType"`
}

func (SquadTypeConstraint) MemoryPackUnmanaged() {}
