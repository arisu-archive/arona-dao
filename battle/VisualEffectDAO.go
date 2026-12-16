package battle

type VisualEffectDAO struct {
	PositionSetting                                     PositionSetting `json:"PositionSetting"`
	StartDelaySecond                                    float32         `json:"StartDelaySecond"`
	DurationSecond                                      float32         `json:"DurationSecond"`
	RemoveWhenSkillCancel                               bool            `json:"RemoveWhenSkillCancel"`
	RemoveWhenLogicEffectIsOff                          bool            `json:"RemoveWhenLogicEffectIsOff"`
	EffectPositionFixed                                 bool            `json:"EffectPositionFixed"`
	IgnorePositionOffsetInMovingAreaWhenEntityIsExpired bool            `json:"IgnorePositionOffsetInMovingAreaWhenEntityIsExpired"`
	PrefabPath                                          *string         `json:"PrefabPath"`
	LinkedEffectPrefabPaths                             []*string       `json:"LinkedEffectPrefabPaths"`
}
