package spotify

import (
	"net/http"
	"time"
)

const (
	tokenURL   = "https://accounts.spotify.com/api/token"
	apiBaseURL = "https://api.spotify.com/v1"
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
