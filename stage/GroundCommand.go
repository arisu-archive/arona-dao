package stage

type GroundCommand interface {
	isGroundCommand()
}

type GroundCommandBase struct {
	CommandID      *string `json:"CommandID"`
	WaitExecuteEnd bool    `json:"WaitExecuteEnd"`
}
