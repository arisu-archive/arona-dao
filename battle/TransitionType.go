package battle

type TransitionType int32

const (
	TransitionType_None             TransitionType = 0
	TransitionType_Linear           TransitionType = 1
	TransitionType_EaseIn           TransitionType = 2
	TransitionType_EaseOut          TransitionType = 3
	TransitionType_EaseInSine       TransitionType = 4
	TransitionType_EaseOutSine      TransitionType = 5
	TransitionType_EaseInOutSine    TransitionType = 6
	TransitionType_EaseInQuad       TransitionType = 7
	TransitionType_EaseOutQuad      TransitionType = 8
	TransitionType_EaseInOutQuad    TransitionType = 9
	TransitionType_EaseInCubic      TransitionType = 10
	TransitionType_EaseOutCubic     TransitionType = 11
	TransitionType_EaseInOutCubic   TransitionType = 12
	TransitionType_EaseInQuart      TransitionType = 13
	TransitionType_EaseOutQuart     TransitionType = 14
	TransitionType_EaseInOutQuart   TransitionType = 15
	TransitionType_EaseInQuint      TransitionType = 16
	TransitionType_EaseOutQuint     TransitionType = 17
	TransitionType_EaseInOutQuint   TransitionType = 18
	TransitionType_EaseInExpo       TransitionType = 19
	TransitionType_EaseOutExpo      TransitionType = 20
	TransitionType_EaseInOutExpo    TransitionType = 21
	TransitionType_EaseInCirc       TransitionType = 22
	TransitionType_EaseOutCirc      TransitionType = 23
	TransitionType_EaseInOutCirc    TransitionType = 24
	TransitionType_EaseInBack       TransitionType = 25
	TransitionType_EaseOutBack      TransitionType = 26
	TransitionType_EaseInOutBack    TransitionType = 27
	TransitionType_EaseInElastic    TransitionType = 28
	TransitionType_EaseOutElastic   TransitionType = 29
	TransitionType_EaseInOutElastic TransitionType = 30
	TransitionType_EaseInBounce     TransitionType = 31
	TransitionType_EaseOutBounce    TransitionType = 32
	TransitionType_EaseInOutBounce  TransitionType = 33
)
