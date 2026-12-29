package stage

type GlobalSaveData struct {
	Position Vector3        `json:"Position"`
	Events   []*GroundEvent `json:"Events"`
}
