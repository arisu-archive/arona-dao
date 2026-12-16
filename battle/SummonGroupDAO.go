package battle

type SummonGroupDAO struct {
	GroupName      *string           `json:"GroupName"`
	Rate           int64             `json:"Rate"`
	SummonEntities []SummonEntityDAO `json:"SummonEntities"`
}
