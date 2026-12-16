package battle

type AuraProcedureCommandType int32

const (
	AuraProcedureCommandType_None             AuraProcedureCommandType = 0
	AuraProcedureCommandType_AuraCancel       AuraProcedureCommandType = 1
	AuraProcedureCommandType_SpawnSkillEntity AuraProcedureCommandType = 2
)
