package constants

type RelayAttemptStatus string

const (
	RelayAttemptStatusSubmitted  RelayAttemptStatus = "SUBMITTED"
	RelayAttemptStatusSuccessful RelayAttemptStatus = "SUCCESSFUL"
	RelayAttemptStatusFailed     RelayAttemptStatus = "FAILED"
	RelayAttemptStatusCancelled  RelayAttemptStatus = "CANCELLED"
)
