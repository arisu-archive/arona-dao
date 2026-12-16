package battle

type AreaCollisionProperty struct {
	TransformType  AreaTransformTypes `json:"TransformType"`
	TransformCount int32              `json:"TransformCount"`
}

func (AreaCollisionProperty) MemoryPackUnmanaged() {}
