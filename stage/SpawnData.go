package stage

type SpawnData struct {
	SpawnTemplateId *string    `json:"SpawnTemplateId"`
	CostumeId       int64      `json:"CostumeId"`
	AIId            int32      `json:"AIId"`
	AppearAction    bool       `json:"AppearAction"`
	SkillLevel      SkillLevel `json:"SkillLevel"`
}
