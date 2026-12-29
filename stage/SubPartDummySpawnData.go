package stage

type SubPartDummySpawnData struct {
	PartName             *string   `json:"PartName"`
	SpawnTemplateId      *string   `json:"SpawnTemplateId"`
	PositionHeight       float32   `json:"PositionHeight"`
	Position             Vector2   `json:"Position"`
	Direction            Vector2   `json:"Direction"`
	SpawnConditionIdList []*string `json:"SpawnConditionIdList"`
	SpawnCommandIdList   []*string `json:"SpawnCommandIdList"`
}
