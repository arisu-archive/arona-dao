package stage

type FormationSaveData struct {
	SectionIndex      int32   `json:"SectionIndex"`
	IgnorePathFind    bool    `json:"IgnorePathFind"`
	Index             int32   `json:"Index"`
	Position          Vector2 `json:"Position"`
	Forward           Vector2 `json:"Forward"`
	Height            float32 `json:"Height"`
	IsEnemy           bool    `json:"IsEnemy"`
	IgnoreNotMoveWait bool    `json:"IgnoreNotMoveWait"`
}
