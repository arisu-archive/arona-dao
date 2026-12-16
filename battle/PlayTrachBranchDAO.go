package battle

type PlayTrachBranchDAO struct {
	PlayTrackGroupName        []*string `json:"PlayTrackGroupName"`
	MuteTrackGroupName        []*string `json:"MuteTrackGroupName"`
	InterruptSkillAction      bool      `json:"InterruptSkillAction"`
	InterruptSkillActionFrame int32     `json:"InterruptSkillActionFrame"`
}
