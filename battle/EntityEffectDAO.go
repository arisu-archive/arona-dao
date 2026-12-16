package battle

type EntityEffectDAO struct {
	EntityName                *string               `json:"EntityName"`
	SkillEntity               *VisualSkillEntityDAO `json:"SkillEntity"`
	FireEffect                VisualEffectDAO       `json:"FireEffect"`
	CreationEffect            VisualEffectDAO       `json:"CreationEffect"`
	LoopEffectAfterCreation   VisualEffectDAO       `json:"LoopEffectAfterCreation"`
	EndEffectAfterLoop        VisualEffectDAO       `json:"EndEffectAfterLoop"`
	SplashEffect              VisualEffectDAO       `json:"SplashEffect"`
	HitWoodEffect             VisualEffectDAO       `json:"HitWoodEffect"`
	HitStoneEffect            VisualEffectDAO       `json:"HitStoneEffect"`
	HitFleshEffect            VisualEffectDAO       `json:"HitFleshEffect"`
	HitMetalEffect            VisualEffectDAO       `json:"HitMetalEffect"`
	MissEffect                VisualEffectDAO       `json:"MissEffect"`
	RemoveEffectAtCancel      VisualEffectDAO       `json:"RemoveEffectAtCancel"`
	AdditionalGuidePrefabPath *string               `json:"AdditionalGuidePrefabPath"`
}
