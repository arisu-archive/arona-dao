package battle

type AreaTimelineDAO struct {
	Frame                          int32         `json:"Frame"`
	SpawnCheckLogicEffetTemplateId *string       `json:"SpawnCheckLogicEffetTemplateId"`
	AreaData                       AreaEntityDAO `json:"AreaData"`
}
