package battle

import (
	"github.com/arisu-archive/arona-flatbuffers/go/flatdata"
)

type SquadTypeCondition struct {
	SquadTypeList []flatdata.SquadType `json:"SquadTypeList"`
}
