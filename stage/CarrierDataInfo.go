package stage

type CarrierDataInfo struct {
	SkillGroupId          *string `json:"skillGroupId"`
	SkillLevel            int32   `json:"skillLevel"`
	SkillCardTexture      *string `json:"skillCardTexture"`
	SkillUseCount         int32   `json:"skillUseCount"`
	ForceCoolTimeComplete bool    `json:"forceCoolTimeComplete"`
}
