package droolsclient

import (
	"bytes"
	"encoding/json"
	"net/http"
	"orders/models"
)

type ValidationResponse struct {
	Approved bool   `json:"approved"`
	Reason   string `json:"reason,omitempty"`
}

func ValidateOrder(order models.Order) (bool, string) {
	body, _ := json.Marshal(order)

	resp, err := http.Post("http://drools-service:8080/validate-order", "application/json", bytes.NewBuffer(body))
	if err != nil {
		return false, "Drools service not reachable"
	}
	defer resp.Body.Close()

	var result ValidationResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return false, "Invalid Drools response"
	}

	return result.Approved, result.Reason
}
