package battle

type SkillProperty int32

const (
	SkillProperty_None                     SkillProperty = 0
	SkillProperty_ReuseCoolTime            SkillProperty = 1
	SkillProperty_CoolTime                 SkillProperty = 2
	SkillProperty_CoolTimeAndStartCoolTime SkillProperty = 3
	SkillProperty_ProjectileRange          SkillProperty = 4
	SkillProperty_TargetingRange           SkillProperty = 5
	SkillProperty_Invalid                  SkillProperty = 6
)
