package battle

type ImmuneEffectBaseDAO struct {
	LogicEffectDAOBase
	Duration    int64 `json:"Duration"`
	Dispellable bool  `json:"Dispellable"`
}
