package battle

import (
	"encoding/json"
)

type SelectExSkillActionDAO struct {
	SkillLogicDAOBase
	Range                  int32                  `json:"Range"`
	MainEntityData         SkillEntityDAO         `json:"MainEntityData"`
	EssentialCandidateRule EssentialCandidateRule `json:"EssentialCandidateRule"`
	OptionalCandidateRule  OptionalCandidateRule  `json:"OptionalCandidateRule"`
	SelectableExSkillList  []SkillSlot            `json:"SelectableExSkillList"`
}

func (*SelectExSkillActionDAO) isSkillLogicDAO() {}

func (v SelectExSkillActionDAO) MarshalJSON() ([]byte, error) {
	type alias SelectExSkillActionDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "SelectExSkillActionDAO",
		alias:              alias(v),
	})
}
