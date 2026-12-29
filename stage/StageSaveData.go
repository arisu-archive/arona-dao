package stage

type StageSaveData struct {
	Version                   *string                     `json:"Version"`
	Global                    *GlobalSaveData             `json:"Global"`
	Sections                  []*SectionSaveData          `json:"Sections"`
	Formations                []*FormationSaveData        `json:"Formations"`
	EnemyFormations           []*FormationSaveData        `json:"EnemyFormations"`
	TemporaryCanUseSkillAreas []*TemporaryCanUseSkillArea `json:"TemporaryCanUseSkillAreas"`
}
