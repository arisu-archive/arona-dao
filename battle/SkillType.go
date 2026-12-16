package battle

type SkillType int32

const (
	SkillType_None                          SkillType = 0
	SkillType_Ex                            SkillType = 1
	SkillType_Passive                       SkillType = 2
	SkillType_Leader                        SkillType = 3
	SkillType_Normal                        SkillType = 4
	SkillType_ExtraPassive                  SkillType = 5
	SkillType_Public                        SkillType = 6
	SkillType_GroupBuff                     SkillType = 8
	SkillType_HexaBuff                      SkillType = 9
	SkillType_EventBuff                     SkillType = 10
	SkillType_TimeAttackGeasPassive         SkillType = 11
	SkillType_HiddenPassive                 SkillType = 12
	SkillType_FavorCollectionScoreBonusBuff SkillType = 13
	SkillType_ApcSynergyPassive             SkillType = 14
)
