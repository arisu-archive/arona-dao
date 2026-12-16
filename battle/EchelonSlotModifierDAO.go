package battle

import (
	"encoding/json"
)

type EchelonSlotModifierDAO struct {
	SkillAbilityModifierDAOBase
	IncludeType      IncludeType       `json:"IncludeType"`
	EchelonSlotInfos []EchelonSlotInfo `json:"EchelonSlotInfos"`
}

func (*EchelonSlotModifierDAO) isSkillAbilityModifierDAO() {}

func (v EchelonSlotModifierDAO) MarshalJSON() ([]byte, error) {
	type alias EchelonSlotModifierDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "EchelonSlotModifierDAO",
		alias:              alias(v),
	})
}
