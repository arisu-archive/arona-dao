package battle

type StatPhase int32

const (
	StatPhase_Invalid         StatPhase = 0
	StatPhase_DefaultStat     StatPhase = 1
	StatPhase_InitialStat     StatPhase = 2
	StatPhase_CurrentStat     StatPhase = 3
	StatPhase_ArenaResultStat StatPhase = 4
)
