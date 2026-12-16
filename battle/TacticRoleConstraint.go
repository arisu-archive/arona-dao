package battle

import (
	"github.com/arisu-archive/arona-flatbuffers/go/flatdata"
)

type TacticRoleConstraint struct {
	TacticRole  []flatdata.TacticRole `json:"TacticRole"`
	IncludeType IncludeType           `json:"IncludeType"`
}
