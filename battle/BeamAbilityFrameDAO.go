package battle

type BeamAbilityFrameDAO struct {
	Phase     BeamPhase         `json:"Phase"`
	Frame     int32             `json:"Frame"`
	Abilities []SkillAbilityDAO `json:"Abilities"`
}
