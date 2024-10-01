package constants

type RelayStatus string

const (
	RelayStatusPending    RelayStatus = "PENDING"
	RelayStatusSubmitted  RelayStatus = "SUBMITTED"
	RelayStatusSuccessful RelayStatus = "SUCCESSFUL"
	RelayStatusFailed     RelayStatus = "FAILED"
	RelayStatusCancelled  RelayStatus = "CANCELLED"
)
