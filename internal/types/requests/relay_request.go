package requests

type RelayRequest struct {
	To    string `json:"to" binding:"required"`
	Value string `json:"value" binding:"required"`
	Data  string `json:"data" binding:"required"`
}
