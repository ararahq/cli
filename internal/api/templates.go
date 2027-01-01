package api

import (
	"fmt"
)

const (
	templatesBasePath = "/v1/templates"
	// listPageSize is the largest page the API serves for templates.
	listPageSize = 200
)

type Template struct {
	ID             string `json:"id"`
	Name           string `json:"name"`
	Category       string `json:"category"`
	Language       string `json:"language"`
	Body           string `json:"bodyPreview"`
	ProviderStatus string `json:"providerStatus,omitempty"`
	CreatedAt      string `json:"createdAt,omitempty"`
}

type templatesPage struct {
	Data       []Template `json:"data"`
	Pagination struct {
		TotalPages int `json:"totalPages"`
	} `json:"pagination"`
}

type TemplateStatusResponse struct {
	Status          string `json:"status"`
	RejectionReason string `json:"rejectionReason,omitempty"`
	Category        string `json:"category"`
}

// ListTemplates returns every template of the account, following the pages.
func (client *Client) ListTemplates() ([]Template, error) {
	var templates []Template
	for page := 0; ; page++ {
		var response templatesPage
		path := fmt.Sprintf("%s?page=%d&size=%d", templatesBasePath, page, listPageSize)
		if getError := client.Get(path, &response); getError != nil {
			return nil, fmt.Errorf("failed to list templates: %w", getError)
		}

		templates = append(templates, response.Data...)
		if page+1 >= response.Pagination.TotalPages {
			return templates, nil
		}
	}
}

func (client *Client) GetTemplateStatus(templateID string) (*TemplateStatusResponse, error) {
	if templateID == "" {
		return nil, fmt.Errorf("template ID cannot be empty")
	}

	path := fmt.Sprintf("%s/%s/status", templatesBasePath, templateID)

	var statusResponse TemplateStatusResponse
	if getError := client.Get(path, &statusResponse); getError != nil {
		return nil, fmt.Errorf("failed to get template status: %w", getError)
	}

	return &statusResponse, nil
}

func (client *Client) DeleteTemplate(templateID string) error {
	if templateID == "" {
		return fmt.Errorf("template ID cannot be empty")
	}

	path := fmt.Sprintf("%s/%s", templatesBasePath, templateID)

	if deleteError := client.Delete(path); deleteError != nil {
		return fmt.Errorf("failed to delete template: %w", deleteError)
	}

	return nil
}
