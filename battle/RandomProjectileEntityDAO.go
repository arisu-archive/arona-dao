package battle

type RandomProjectileEntityDAO struct {
	SpawnProb      int32               `json:"SpawnProb"`
	ProjectileData ProjectileEntityDAO `json:"ProjectileData"`
}
