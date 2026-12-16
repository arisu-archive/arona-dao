package battle

type SkillEntityTimelineDAO struct {
	Frame                int32          `json:"Frame"`
	DamageDistributeRate int64          `json:"DamageDistributeRate"`
	Entity               SkillEntityDAO `json:"Entity"`
}
