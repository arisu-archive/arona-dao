package battle

import (
	"github.com/arisu-archive/arona-flatbuffers/go/flatdata"
)

type EchelonSlotInfo struct {
	EchelonSlotType   flatdata.EchelonSlot `json:"EchelonSlotType"`
	EchelonSlotNumber int32                `json:"EchelonSlotNumber"`
}

func (EchelonSlotInfo) MemoryPackUnmanaged() {}
