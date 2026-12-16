package battle

type EffectPositionSource int32

const (
	EffectPositionSource_None                  EffectPositionSource = 0
	EffectPositionSource_Invoker               EffectPositionSource = 1
	EffectPositionSource_Target                EffectPositionSource = 2
	EffectPositionSource_Position              EffectPositionSource = 3
	EffectPositionSource_AllyBack              EffectPositionSource = 4
	EffectPositionSource_EnemyBack             EffectPositionSource = 5
	EffectPositionSource_WorldPosition         EffectPositionSource = 6
	EffectPositionSource_ProjectileEntity      EffectPositionSource = 7
	EffectPositionSource_ProjectileDestination EffectPositionSource = 8
)
