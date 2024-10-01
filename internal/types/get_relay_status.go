package types

type GetRelayStatus struct {
	ExternalId string `json:"externalId" binding:"required"`
}
