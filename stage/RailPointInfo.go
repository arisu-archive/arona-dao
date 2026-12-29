package stage

type RailPointInfo struct {
	UseTableData      bool    `json:"UseTableData"`
	Position          Vector3 `json:"Position"`
	MinCameraDistance float32 `json:"MinCameraDistance"`
	MaxCameraDistance float32 `json:"MaxCameraDistance"`
	CameraForward     Vector3 `json:"CameraForward"`
}
