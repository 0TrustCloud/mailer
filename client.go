package mailer

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// Client sends mail via the 0Trust mail service HTTP API.
type Client struct {
	BaseURL    string
	APIToken   string
	HTTPClient *http.Client
}

func New(baseURL, apiToken string) *Client {
	baseURL = strings.TrimRight(strings.TrimSpace(baseURL), "/")
	return &Client{
		BaseURL:  baseURL,
		APIToken: strings.TrimSpace(apiToken),
		HTTPClient: &http.Client{
			Timeout: 15 * time.Second,
		},
	}
}

func (c *Client) Enabled() bool {
	return c != nil && c.BaseURL != "" && c.APIToken != ""
}

func (c *Client) Send(ctx context.Context, msg Message) (SendResponse, error) {
	var out SendResponse
	if !c.Enabled() {
		return out, fmt.Errorf("mailer not configured")
	}
	body, err := json.Marshal(msg)
	if err != nil {
		return out, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.BaseURL+"/api/v1/send", bytes.NewReader(body))
	if err != nil {
		return out, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.APIToken)
	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return out, err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return out, fmt.Errorf("mail send HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(raw)))
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		return out, err
	}
	return out, nil
}

func (c *Client) SendTemplate(ctx context.Context, template string, to []string, vars map[string]string) error {
	_, err := c.Send(ctx, Message{
		To:       to,
		Template: template,
		Vars:     vars,
	})
	return err
}