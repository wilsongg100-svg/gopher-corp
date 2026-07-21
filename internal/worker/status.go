package worker

type Status string

const (
	Idle         Status = "Idle"
	Working      Status = "Working"
	BurnedOut    Status = "BurnedOut"
	Sick         Status = "Sick"
	OnVacation   Status = "OnVacation"
	Interviewing Status = "Interviewing"
)
