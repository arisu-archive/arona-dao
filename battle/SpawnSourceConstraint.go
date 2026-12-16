package battle

type SpawnSourceConstraint struct {
	SpawnSources []SpawnSourceConstraint_SourceType `json:"SpawnSources"`
	IncludeType  IncludeType                        `json:"IncludeType"`
}
