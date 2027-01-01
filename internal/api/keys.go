package api

import (
	"errors"
	"fmt"
	"strings"
)

const (
	// #nosec G101 -- HTTP path constant, not a credential.
	apiKeysBasePath = "/v1/api-keys"
)

type APIKeyInfo struct {
	ID         string `json:"id"`
	Prefix     string `json:"prefix"`
	LastFour   string `json:"lastFour"`
	Mode       string `json:"mode"`
	CreatedAt  string `json:"createdAt"`
	LastUsedAt string `json:"lastUsedAt,omitempty"`
}

type GeneratedAPIKey struct {
	PlainTextKey string `json:"plainTextKey"`
}

// ErrKeysNeedSession is returned before any request: the API manages keys only
// for a signed-in person, never for another API key.
var ErrKeysNeedSession = errors.New("API keys cannot be managed with an API key: run 'arara login' (browser) and try again, or use the dashboard")

func (client *Client) usesAPIKey() bool {
	return strings.HasPrefix(client.apiKey, "ara_")
}

func (client *Client) ListAPIKeys() ([]APIKeyInfo, error) {
	if client.usesAPIKey() {
		return nil, ErrKeysNeedSession
	}

	var apiKeys []APIKeyInfo
	if getError := client.Get(apiKeysBasePath, &apiKeys); getError != nil {
		return nil, fmt.Errorf("failed to list API keys: %w", getError)
	}

	return apiKeys, nil
}

// Mode reports what the server actually issued, read from the key prefix.
func (key *GeneratedAPIKey) Mode() string {
	switch {
	case strings.HasPrefix(key.PlainTextKey, KeyPrefixLive):
		return "LIVE"
	case strings.HasPrefix(key.PlainTextKey, KeyPrefixTest):
		return "TEST"
	default:
		return "UNKNOWN"
	}
}

// CreateAPIKey takes no mode: the API only issues LIVE keys.
func (client *Client) CreateAPIKey(name string) (*GeneratedAPIKey, error) {
	if client.usesAPIKey() {
		return nil, ErrKeysNeedSession
	}

	if name == "" {
		return nil, fmt.Errorf("name cannot be empty — describe where the key will be used")
	}

	body := map[string]string{"name": name}

	var generatedKey GeneratedAPIKey
	if postError := client.Post(apiKeysBasePath, body, &generatedKey); postError != nil {
		return nil, fmt.Errorf("failed to create API key: %w", postError)
	}

	return &generatedKey, nil
}

func (client *Client) RevokeAPIKey(keyID string) error {
	if client.usesAPIKey() {
		return ErrKeysNeedSession
	}

	if keyID == "" {
		return fmt.Errorf("API key ID cannot be empty")
	}

	path := fmt.Sprintf("%s/%s", apiKeysBasePath, keyID)

	if deleteError := client.Delete(path); deleteError != nil {
		return fmt.Errorf("failed to revoke API key: %w", deleteError)
	}

	return nil
}
