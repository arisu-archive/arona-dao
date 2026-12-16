package battle

type AuraProcedureCommandDAO struct {
	Type            AuraProcedureCommandType `json:"Type"`
	SkillEntityData SkillEntityDAO           `json:"SkillEntityData"`
}
