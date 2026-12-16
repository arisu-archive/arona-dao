package battle

import (
	"github.com/arisu-archive/arona-flatbuffers/go/flatdata"
)

type TargetSortRule struct {
	IsValid              bool               `json:"IsValid"`
	SortCriteria         TargetSortCriteria `json:"SortCriteria"`
	SortStat             flatdata.StatType  `json:"SortStat"`
	SortParameter        *string            `json:"SortParameter"`
	OrderBy              TargetSortOrder    `json:"OrderBy"`
	Reindexing           int32              `json:"Reindexing"`
	AllowedSummonedCount int32              `json:"AllowedSummonedCount"`
	RandomTargetSelect   bool               `json:"RandomTargetSelect"`
}
