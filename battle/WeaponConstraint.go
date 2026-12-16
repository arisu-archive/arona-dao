package battle

import (
	"github.com/arisu-archive/arona-flatbuffers/go/flatdata"
)

type WeaponConstraint struct {
	Weapon      flatdata.WeaponType `json:"Weapon"`
	IncludeType IncludeType         `json:"IncludeType"`
}

func (WeaponConstraint) MemoryPackUnmanaged() {}
