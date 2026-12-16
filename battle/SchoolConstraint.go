package battle

import (
	"github.com/arisu-archive/arona-flatbuffers/go/flatdata"
)

type SchoolConstraint struct {
	School      flatdata.School `json:"School"`
	IncludeType IncludeType     `json:"IncludeType"`
}

func (SchoolConstraint) MemoryPackUnmanaged() {}
