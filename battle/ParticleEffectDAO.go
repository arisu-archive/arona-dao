package battle

type ParticleEffectDAO struct {
	ParticleEffectName      *string   `json:"ParticleEffectName"`
	PrefabPath              *string   `json:"PrefabPath"`
	Duration                float32   `json:"Duration"`
	StartDelay              float32   `json:"StartDelay"`
	LinkedEffectPrefabPaths []*string `json:"LinkedEffectPrefabPaths"`
}
