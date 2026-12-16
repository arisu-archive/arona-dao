package battle

type AbilityDAOWithOrder struct {
	OrderNumber int32           `json:"OrderNumber"`
	Ability     SkillAbilityDAO `json:"Ability"`
}
