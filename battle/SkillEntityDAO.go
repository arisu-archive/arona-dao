package battle

type SkillEntityDAO interface {
	isSkillEntityDAO()
}

type SkillEntityDAOBase struct {
	Name                                    *string                `json:"name"`
	EntityName                              *string                `json:"EntityName"`
	SpawnRate                               int64                  `json:"SpawnRate"`
	SpawnDelay                              int64                  `json:"SpawnDelay"`
	ApplyType                               SkillApplyType         `json:"ApplyType"`
	DecideTiming                            TransformDecideTiming  `json:"DecideTiming"`
	EntitySpawnIncludeOutOfRangeInputTarget bool                   `json:"EntitySpawnIncludeOutOfRangeInputTarget"`
	SpawnPositionType                       SpawnPositionTypes     `json:"SpawnPositionType"`
	SpawnWorldPosition                      Vector2                `json:"SpawnWorldPosition"`
	PositionOffset                          Vector2                `json:"PositionOffset"`
	PositionRandomOffsetRange               int32                  `json:"PositionRandomOffsetRange"`
	OffsetDirectionType                     SpawnDirectionTypes    `json:"OffsetDirectionType"`
	SpawnDirectionType                      SpawnDirectionTypes    `json:"SpawnDirectionType"`
	OverrideTargetingRule                   bool                   `json:"OverrideTargetingRule"`
	TargetSortRule                          TargetSortRule         `json:"TargetSortRule"`
	EssentialCandidateRule                  EssentialCandidateRule `json:"EssentialCandidateRule"`
	OptionalCandidateRule                   OptionalCandidateRule  `json:"OptionalCandidateRule"`
	HighlightOption                         HighlightOption        `json:"HighlightOption"`
	CheckSpawnPositionMovable               bool                   `json:"CheckSpawnPositionMovable"`
	TargetContainerIndex                    int32                  `json:"TargetContainerIndex"`
}
