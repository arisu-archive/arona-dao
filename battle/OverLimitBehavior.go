package battle

type OverLimitBehavior int32

const (
	OverLimitBehavior_None                           OverLimitBehavior = 0
	OverLimitBehavior_Kill                           OverLimitBehavior = 1
	OverLimitBehavior_Retreat                        OverLimitBehavior = 2
	OverLimitBehavior_OverLimitAbility               OverLimitBehavior = 3
	OverLimitBehavior_ApplyAbilityAndRemoveFromGroup OverLimitBehavior = 4
)
