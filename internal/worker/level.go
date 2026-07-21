package worker

type Level string

const (
	XPThresholdMid    = 500  // Junior -> Mid
	XPThresholdSenior = 2000 // Mid -> Senior
	XPThresholdLead   = 5000 // Senior -> Tech Lead
)

const (
	Junior Level = "Junior"
	Mid    Level = "Mid"
	Senior Level = "Senior"
	Lead   Level = "Lead"
)
