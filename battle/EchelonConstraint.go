package battle

type EchelonConstraint struct {
	CountConstraint  CountConstraint  `json:"CountConstraint"`
	SchoolConstraint SchoolConstraint `json:"SchoolConstraint"`
	WeaponConstraint WeaponConstraint `json:"WeaponConstraint"`
}

func (EchelonConstraint) MemoryPackUnmanaged() {}
