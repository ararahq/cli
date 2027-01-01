package api

import (
	"fmt"
)

// The route without /v1 only accepts the panel session, not API keys.
const numbersBasePath = "/v1/organizations/me/numbers"

type PhoneNumberResponse struct {
	ID          string `json:"id"`
	PhoneNumber string `json:"phoneNumber"`
	Name        string `json:"name"`
}

type numbersListResponse struct {
	Numbers []PhoneNumberResponse `json:"numbers"`
}

func (client *Client) ListNumbers() ([]PhoneNumberResponse, error) {
	var response numbersListResponse
	if getError := client.Get(numbersBasePath, &response); getError != nil {
		return nil, fmt.Errorf("failed to list phone numbers: %w", getError)
	}

	return response.Numbers, nil
}
