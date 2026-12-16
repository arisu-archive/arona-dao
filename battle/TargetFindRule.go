package battle

type TargetFindRule struct {
	Sort               TargetSortRule         `json:"Sort"`
	EssentialCandidate EssentialCandidateRule `json:"EssentialCandidate"`
	OptionalCandidate  OptionalCandidateRule  `json:"OptionalCandidate"`
}
