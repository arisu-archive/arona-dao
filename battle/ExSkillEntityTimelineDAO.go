package battle

type ExSkillEntityTimelineDAO struct {
	SkillEntityTimelineDAO
	Tag                                   AbilityActivateTag  `json:"Tag"`
	InvokerDirectionOverride              SpawnDirectionTypes `json:"InvokerDirectionOverride"`
	InvokerDirectionOverrideWorldPosition Vector2             `json:"InvokerDirectionOverrideWorldPosition"`
}
