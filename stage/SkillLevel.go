package stage

type SkillLevel struct {
	ExSkill           []int32 `json:"ExSkill"`
	PublicSkill       []int32 `json:"PublicSkill"`
	PassiveSkill      []int32 `json:"PassiveSkill"`
	ExtraPassiveSkill []int32 `json:"ExtraPassiveSkill"`
}
