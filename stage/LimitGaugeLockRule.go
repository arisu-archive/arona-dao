package stage

type LimitGaugeLockRule struct {
	Trigger      LimitBreakGaugeLockTrigger `json:"Trigger"`
	ParamString0 *string                    `json:"ParamString0"`
	Parameter0   int64                      `json:"Parameter0"`
	Parameter1   int64                      `json:"Parameter1"`
}
