package battle

type ProjectileEntityDAO interface {
	isProjectileEntityDAO()
}

type ProjectileEntityDAOBase struct {
	SkillEntityDAOBase
	DestinationType                      SpawnPositionTypes     `json:"DestinationType"`
	DestinationWorldPosition             Vector2                `json:"DestinationWorldPosition"`
	DestinationPositionOffset            Vector2                `json:"DestinationPositionOffset"`
	DestinationPositionRandomOffsetRange int32                  `json:"DestinationPositionRandomOffsetRange"`
	DestinationOffsetDirectionType       SpawnDirectionTypes    `json:"DestinationOffsetDirectionType"`
	ReduceDamageRatePerHit               int64                  `json:"ReduceDamageRatePerHit"`
	MaxReducedDamageRate                 int64                  `json:"MaxReducedDamageRate"`
	ProjectileType                       ProjectileTypes        `json:"ProjectileType"`
	ShapeType                            ShapeType              `json:"ShapeType"`
	Width                                int64                  `json:"Width"`
	Height                               int64                  `json:"Height"`
	Speed                                int64                  `json:"Speed"`
	FireDelayFrame                       int32                  `json:"FireDelayFrame"`
	IsStickToTargetAfterHit              bool                   `json:"IsStickToTargetAfterHit"`
	Abilities                            []SkillAbilityDAO      `json:"Abilities"`
	SplashDelayFrame                     int32                  `json:"SplashDelayFrame"`
	SplashAreaEntityData                 AreaEntityDAO          `json:"SplashAreaEntityData"`
	AreaSpawnerData                      *AreaSpawnerDAO        `json:"AreaSpawnerData"`
	SkillEntitySpawnerData               *SkillEntitySpawnerDAO `json:"SkillEntitySpawnerData"`
	SplashEachTarget                     bool                   `json:"SplashEachTarget"`
}
