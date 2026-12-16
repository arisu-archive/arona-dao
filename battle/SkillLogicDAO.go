package battle

type SkillLogicDAO interface {
	isSkillLogicDAO()
}

type SkillLogicDAOBase struct {
	Name         *string `json:"name"`
	SkillDataKey *string `json:"SkillDataKey"`
}
