package battle

import (
	"github.com/arisu-archive/arona-flatbuffers/go/flatdata"
)

type TacticRoleCondition struct {
	TacticRoleList []flatdata.TacticRole `json:"TacticRoleList"`
}
