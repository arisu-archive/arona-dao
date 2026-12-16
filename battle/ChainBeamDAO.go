package battle

type ChainBeamDAO struct {
	Phase                         BeamPhase      `json:"Phase"`
	CheckTargetRadiusToSpawn      int32          `json:"CheckTargetRadiusToSpawn"`
	AllowParentTargetDupilication bool           `json:"AllowParentTargetDupilication"`
	MaxBranchCount                int32          `json:"MaxBranchCount"`
	BeamEntityData                *BeamEntityDAO `json:"BeamEntityData"`
}
