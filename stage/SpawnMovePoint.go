package stage

type SpawnMovePoint struct {
	GroundPoint
	NeedFindPath bool `json:"NeedFindPath"`
}
