package stage

type SkillInfo struct {
	SkillGroupId                        *string `json:"SkillGroupId"`
	SkillLevel                          int32   `json:"SkillLevel"`
	UseToDefaultNotUsingSkillTargetRule bool    `json:"UseToDefaultNotUsingSkillTargetRule"`
}
