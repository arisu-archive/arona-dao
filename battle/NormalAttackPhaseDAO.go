package battle

type NormalAttackPhaseDAO struct {
	Description           *string                     `json:"Description"`
	PhaseDataId           int32                       `json:"PhaseDataId"`
	OnEnterNormalAttack   []*NormalAttackPhaseControl `json:"OnEnterNormalAttack"`
	AfterAttackEnter      []*NormalAttackPhaseControl `json:"AfterAttackEnter"`
	AfterReload           []*NormalAttackPhaseControl `json:"AfterReload"`
	AfterAttackStart      []*NormalAttackPhaseControl `json:"AfterAttackStart"`
	AfterAttackIng        []*NormalAttackPhaseControl `json:"AfterAttackIng"`
	AfterAttackBurstDelay []*NormalAttackPhaseControl `json:"AfterAttackBurstDelay"`
	AfterAttackFinish     []*NormalAttackPhaseControl `json:"AfterAttackFinish"`
	AfterMountWeapon      []*NormalAttackPhaseControl `json:"AfterMountWeapon"`
	AfterUnmountWeapon    []*NormalAttackPhaseControl `json:"AfterUnmountWeapon"`
	AfterSearchNewTarget  []*NormalAttackPhaseControl `json:"AfterSearchNewTarget"`
}
