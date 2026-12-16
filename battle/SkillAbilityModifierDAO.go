package battle

type SkillAbilityModifierDAO interface {
	isSkillAbilityModifierDAO()
}

type SkillAbilityModifierDAOBase struct {
	CheckTarget ModifierCheckTarget `json:"CheckTarget"`
}
