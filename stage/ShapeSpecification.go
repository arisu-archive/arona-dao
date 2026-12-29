package stage

type ShapeSpecification struct {
	Type             ShapeType `json:"Type"`
	PositionOffset   Vector2   `json:"PositionOffset"`
	AngleOffset      int32     `json:"AngleOffset"`
	CircleRadius     float32   `json:"CircleRadius"`
	DonutOuterRadius float32   `json:"DonutOuterRadius"`
	DonutInnerRadius float32   `json:"DonutInnerRadius"`
	DonutAngle       int32     `json:"DonutAngle"`
	FanRadius        float32   `json:"FanRadius"`
	FanAngle         int32     `json:"FanAngle"`
	OBBWidth         float32   `json:"OBBWidth"`
	OBBHeight        float32   `json:"OBBHeight"`
}

func (ShapeSpecification) MemoryPackUnmanaged() {}
