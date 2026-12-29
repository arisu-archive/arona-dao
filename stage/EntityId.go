package stage

type EntityId struct {
	UniqueId int32 `json:"uniqueId"`
}

func (EntityId) MemoryPackUnmanaged() {}
