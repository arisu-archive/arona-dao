package stage

type TemporaryCanUseSkillArea struct {
	IsHideVisual bool     `json:"IsHideVisual"`
	CommandId    *string  `json:"CommandId"`
	Radius       int64    `json:"Radius"`
	GroupTag     GroupTag `json:"GroupTag"`
	Position     Vector3  `json:"Position"`
	RadiusSqr    float32  `json:"RadiusSqr"`
	Position2D   Vector2  `json:"Position2D"`
}
