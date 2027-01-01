package api

import (
	"fmt"
	"net/url"
)

const (
	contactsBasePath    = "/v1/contacts"
	contactsBatchPath   = "/v1/contacts/batch"
	contactsStatsPath   = "/v1/contacts/stats"
	defaultContactsPage = 0
	defaultContactsSize = 20
)

type ContactRequest struct {
	Name       string         `json:"name"`
	Phone      string         `json:"phone"`
	Email      string         `json:"email,omitempty"`
	Attributes map[string]any `json:"attributes,omitempty"`
}

type ContactResponse struct {
	ID         string         `json:"id"`
	Name       string         `json:"name"`
	Phone      string         `json:"phone"`
	Email      string         `json:"email,omitempty"`
	Attributes map[string]any `json:"attributes,omitempty"`
	CreatedAt  string         `json:"createdAt"`
}

type ContactsListResponse struct {
	Contacts   []ContactResponse `json:"contacts"`
	Total      int64             `json:"total"`
	Page       int               `json:"page"`
	Size       int               `json:"size"`
	TotalPages int               `json:"totalPages"`
}

// ContactImportResult is what the API did with an import: some rows can be
// skipped or refused while the request itself succeeds.
type ContactImportResult struct {
	ImportID string               `json:"importId"`
	Created  int                  `json:"created"`
	Updated  int                  `json:"updated"`
	Skipped  int                  `json:"skipped"`
	Errors   []ContactImportError `json:"errors"`
}

// ContactImportError is one refused row, by its position in the request.
type ContactImportError struct {
	Index  int    `json:"index"`
	Phone  string `json:"phone"`
	Reason string `json:"reason"`
}

func (client *Client) ListContacts(query string, page int, size int) (*ContactsListResponse, error) {
	if page < 0 {
		page = defaultContactsPage
	}

	if size <= 0 {
		size = defaultContactsSize
	}

	path := fmt.Sprintf("%s?page=%d&size=%d", contactsBasePath, page, size)
	if query != "" {
		path = fmt.Sprintf("%s&q=%s", path, url.QueryEscape(query))
	}

	var response ContactsListResponse
	if getError := client.Get(path, &response); getError != nil {
		return nil, fmt.Errorf("failed to list contacts: %w", getError)
	}

	return &response, nil
}

func (client *Client) GetContact(phone string) (*ContactResponse, error) {
	if phone == "" {
		return nil, fmt.Errorf("phone number cannot be empty")
	}

	path := fmt.Sprintf("%s/%s", contactsBasePath, phone)

	var response ContactResponse
	if getError := client.Get(path, &response); getError != nil {
		return nil, fmt.Errorf("failed to get contact: %w", getError)
	}

	return &response, nil
}

func (client *Client) ImportContacts(contacts []ContactRequest) (*ContactImportResult, error) {
	if len(contacts) == 0 {
		return nil, fmt.Errorf("contacts list cannot be empty for import")
	}

	var response ContactImportResult
	if postError := client.Post(contactsBatchPath, contacts, &response); postError != nil {
		return nil, fmt.Errorf("failed to import contacts: %w", postError)
	}

	return &response, nil
}

func (client *Client) GetContactStats() (map[string]int64, error) {
	var stats map[string]int64
	if getError := client.Get(contactsStatsPath, &stats); getError != nil {
		return nil, fmt.Errorf("failed to get contact stats: %w", getError)
	}

	return stats, nil
}
