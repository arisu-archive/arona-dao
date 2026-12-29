package stage

type Entity struct {
	EntityId        EntityId  `json:"EntityId"`
	Active          bool      `json:"Active"`
	ConditionIdList []*string `json:"ConditionIdList"`
	CommandIdList   []*string `json:"CommandIdList"`
}
