package battle

type BattleItemEffectDAO struct {
	BattleItemName *string         `json:"BattleItemName"`
	Effect         VisualEffectDAO `json:"Effect"`
}
