package battle

type SkillAbilityDAO interface {
	isSkillAbilityDAO()
}

type SkillAbilityDAOBase struct {
	Name                 *string                   `json:"name"`
	StartDelay           int32                     `json:"StartDelay"`
	LogicEffectGroupIds  []*string                 `json:"LogicEffectGroupIds"`
	Modifiers            []SkillAbilityModifierDAO `json:"Modifiers"`
	IsReferenceSkillSlot bool                      `json:"IsReferenceSkillSlot"`
	ReferenceSkillSlot   SkillSlot                 `json:"ReferenceSkillSlot"`
}
