package battle

import (
	"github.com/arisu-archive/arona-flatbuffers/go/flatdata"
)

type ArmorTypeCondition struct {
	ArmorTypeList []flatdata.ArmorType `json:"ArmorTypeList"`
}
