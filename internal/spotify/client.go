package spotify

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/guii55/music-library/internal/track"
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

func (c *Client) getJSON(ctx context.Context, endpoint string, dst any) error {

	token, err := c.getToken(ctx)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return fmt.Errorf("spotify: criar requisicao: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("spotify: enviar requisicao: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return fmt.Errorf("spotify: %w", track.ErrNotFound)
	}
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("spotify: status %d", resp.StatusCode)
	}
	if err := json.NewDecoder(resp.Body).Decode(dst); err != nil {
		return fmt.Errorf("spotify: ler resposta: %w", err)
	}
	return nil
}
func (c *Client) GetTrack(ctx context.Context, spotifyID string) (track.Track, error) {
	endpoint := apiBaseURL + "/tracks/" + url.PathEscape(spotifyID)
	var t apiTrack
	if err := c.getJSON(ctx, endpoint, &t); err != nil {
		return track.Track{}, err
	}
	return toTrack(t), nil
}

func (c *Client) Search(ctx context.Context, query string, limit int) ([]track.Track, error) {
	params := url.Values{}
	params.Set("q", query)
	params.Set("type", "track")
	params.Set("limit", strconv.Itoa(limit))
	endpoint := apiBaseURL + "/search?" + params.Encode()

	var sr searchResponse
	if err := c.getJSON(ctx, endpoint, &sr); err != nil {
		return nil, err
	}
	tracks := make([]track.Track, 0, len(sr.Tracks.Items))
	for _, item := range sr.Tracks.Items {
		tracks = append(tracks, toTrack(item))
	}
	return tracks, nil
}
