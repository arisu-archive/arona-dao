package battle

import (
	"encoding/json"
)

type CountSquadAbsenceModifierDAO struct {
	SkillAbilityModifierDAOBase
	AbsenceType     SquadAbsenceType `json:"AbsenceType"`
	AbsenceRangeMin int32            `json:"AbsenceRangeMin"`
	AbsenceRangeMax int32            `json:"AbsenceRangeMax"`
	IncludeType     IncludeType      `json:"IncludeType"`
}

func (*CountSquadAbsenceModifierDAO) isSkillAbilityModifierDAO() {}

func (v CountSquadAbsenceModifierDAO) MarshalJSON() ([]byte, error) {
	type alias CountSquadAbsenceModifierDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "CountSquadAbsenceModifierDAO",
		alias:              alias(v),
	})
}
