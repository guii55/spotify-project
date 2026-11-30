package spotify

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	tokenURL    = "https://accounts.spotify.com/api/token"
	apiBaseURL  = "https://api.spotify.com/v1"
	tokenMargin = 60 * time.Second
)

type Client struct {
	http         *http.Client
	clientID     string
	clientSecret string
	token        string
	expiresAt    time.Time
}

func New(clientID, clientSecret string) *Client {
	return &Client{
		http:         &http.Client{Timeout: 10 * time.Second},
		clientID:     clientID,
		clientSecret: clientSecret,
	}
}

type tokenResponse struct {
	AccessToken string `json:"access_token"`
	ExpiresIn   int    `json:"expires_in"`
}

func (c *Client) getToken(ctx context.Context) (string, error) {
	if c.token != "" && time.Now().Before(c.expiresAt.Add((-tokenMargin))) {
		return c.token, nil
	}
	body := url.Values{"grant_type": {"client_credentials"}}.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, tokenURL, strings.NewReader(body))
	if err != nil {
		return "", fmt.Errorf("spotify: criar requisicao de token: %w", err)
	}
	req.SetBasicAuth(c.clientID, c.clientSecret)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := c.http.Do(req)
	if err != nil {
		return "", fmt.Errorf("spotify: pedir token: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("spotify: pedir token: status %d", resp.StatusCode)
	}

	var tr tokenResponse
	err = json.NewDecoder(resp.Body).Decode(&tr)
	if err != nil {
		return "", fmt.Errorf("spotify: ler token: %w", err)
	}
	c.token = tr.AccessToken
	c.expiresAt = time.Now().Add(time.Duration(tr.ExpiresIn) * time.Second)

	return c.token, nil

}
