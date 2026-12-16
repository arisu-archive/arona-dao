package battle

type SkillVisualDAO struct {
	Name                *string                     `json:"name"`
	VisualDataKey       *string                     `json:"VisualDataKey"`
	GuidePrefabPath     *string                     `json:"GuidePrefabPath"`
	ActionEffects       []*ActionEffectDAO          `json:"ActionEffects"`
	EntityEffects       EntityEffectCollection      `json:"EntityEffects"`
	LogicEffectVisuals  LogicEffectVisualCollection `json:"LogicEffectVisuals"`
	BattleItems         BattleItemEffectCollection  `json:"BattleItems"`
	ParticleEffectDatas []*ParticleEffectDAO        `json:"ParticleEffectDatas"`
}
