package battle

type ExtraStatType int32

const (
	ExtraStatType_None                      ExtraStatType = 0
	ExtraStatType_InvokerCurrentHP          ExtraStatType = 1
	ExtraStatType_TargetCurrentHP           ExtraStatType = 2
	ExtraStatType_InvokerMaxHP              ExtraStatType = 3
	ExtraStatType_TargetMaxHP               ExtraStatType = 4
	ExtraStatType_InvokerLostHP             ExtraStatType = 5
	ExtraStatType_TargetLostHP              ExtraStatType = 6
	ExtraStatType_InvokerMaxHPCapGaugeValue ExtraStatType = 7
	ExtraStatType_TargetMaxHPCapGaugeValue  ExtraStatType = 8
	ExtraStatType_InvokerDefaultDefense     ExtraStatType = 9
	ExtraStatType_TargetDefaultDefense      ExtraStatType = 10
	ExtraStatType_InvokerCurrentDefense     ExtraStatType = 11
	ExtraStatType_TargetCurrentDefense      ExtraStatType = 12
)
