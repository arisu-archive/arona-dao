package battle

import (
	"github.com/arisu-archive/arona-flatbuffers/go/flatdata"
)

type BulletTypeCondition struct {
	BulletTypeList []flatdata.BulletType `json:"BulletTypeList"`
}
