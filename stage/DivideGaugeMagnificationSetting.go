package stage

type DivideGaugeMagnificationSetting struct {
	StartTime         int32                        `json:"StartTime"`
	EndTime           int32                        `json:"EndTime"`
	MagnificationList []*GaugeMagnificationSetting `json:"MagnificationList"`
	StartTick         int32                        `json:"StartTick"`
	EndTick           int32                        `json:"EndTick"`
}
