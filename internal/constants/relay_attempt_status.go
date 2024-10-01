package constants

type RelayAttemptStatus string

const (
	RelayAttemptStatusSubmitted RelayAttemptStatus = "SUBMITTED"
	RelayAttemptStatusRelayed   RelayAttemptStatus = "SUCCESSFUL"
	RelayAttemptStatusFailed    RelayAttemptStatus = "FAILED"
	RelayAttemptStatusCancelled RelayAttemptStatus = "CANCELLED"
)
