package battle

type ModifierCheckTarget int32

const (
	ModifierCheckTarget_Caster                 ModifierCheckTarget = 0
	ModifierCheckTarget_Target                 ModifierCheckTarget = 1
	ModifierCheckTarget_CasterAlly             ModifierCheckTarget = 2
	ModifierCheckTarget_CasterEnemy            ModifierCheckTarget = 3
	ModifierCheckTarget_All                    ModifierCheckTarget = 4
	ModifierCheckTarget_CasterAllyExceptCaster ModifierCheckTarget = 5
)
