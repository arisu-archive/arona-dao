package battle

import (
	"encoding/json"
)

type RandomProjectileEntitySpawnerDAO struct {
	SkillEntityDAOBase
	EntityList []*RandomProjectileEntityDAO `json:"EntityList"`
}

func (*RandomProjectileEntitySpawnerDAO) isSkillEntityDAO() {}

func (v RandomProjectileEntitySpawnerDAO) MarshalJSON() ([]byte, error) {
	type alias RandomProjectileEntitySpawnerDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "RandomProjectileEntitySpawnerDAO",
		alias:              alias(v),
	})
}
