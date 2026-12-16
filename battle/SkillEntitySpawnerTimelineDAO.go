package battle

type SkillEntitySpawnerTimelineDAO struct {
	SkillEntityTimelineDAO
	SpawnCondition                EntitySpawnCondition            `json:"SpawnCondition"`
	SpawnConditionParameter       *string                         `json:"SpawnConditionParameter"`
	SpawnConditionParameterForTag *string                         `json:"SpawnConditionParameterForTag"`
	SpawnConditionCheckTarget     EntitySpawnConditionCheckTarget `json:"SpawnConditionCheckTarget"`
	UsePlayTrackBranch            bool                            `json:"UsePlayTrackBranch"`
	PlayTrackBranch               *PlayTrachBranchDAO             `json:"PlayTrackBranch"`
}
