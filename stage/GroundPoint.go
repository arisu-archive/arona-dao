package stage

type GroundPoint struct {
	Entity
	TileX          int32   `json:"TileX"`
	TileY          int32   `json:"TileY"`
	PositionHeight float32 `json:"PositionHeight"`
	Position       Vector2 `json:"Position"`
	Direction      Vector2 `json:"Direction"`
}
