package battle

import (
	"github.com/arisu-archive/arona-flatbuffers/go/flatdata"
)

type BulletConstraint struct {
	BulletType  flatdata.BulletType `json:"BulletType"`
	IncludeType IncludeType         `json:"IncludeType"`
}

func (BulletConstraint) MemoryPackUnmanaged() {}
