package battle

type NormalAttackAnimationFrameKey int32

const (
	NormalAttackAnimationFrameKey_None                      NormalAttackAnimationFrameKey = 0
	NormalAttackAnimationFrameKey_AttackEnterDuration       NormalAttackAnimationFrameKey = 1
	NormalAttackAnimationFrameKey_AttackStartDuration       NormalAttackAnimationFrameKey = 2
	NormalAttackAnimationFrameKey_AttackEndDuration         NormalAttackAnimationFrameKey = 3
	NormalAttackAnimationFrameKey_AttackBurstRoundOverDelay NormalAttackAnimationFrameKey = 4
	NormalAttackAnimationFrameKey_AttackIngDuration         NormalAttackAnimationFrameKey = 5
	NormalAttackAnimationFrameKey_AttackReloadDuration      NormalAttackAnimationFrameKey = 6
	NormalAttackAnimationFrameKey_AttackReadyStartDuration  NormalAttackAnimationFrameKey = 7
	NormalAttackAnimationFrameKey_AttackReadyEndDuration    NormalAttackAnimationFrameKey = 8
)
