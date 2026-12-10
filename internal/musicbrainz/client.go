package musicbrainz

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"sync"
	"time"
)

const baseURL = "https://musicbrainz.org/ws/2"
const minInterval = time.Second

var errNotFound = errors.New("musicbrainz: nao encontrado")

type Client struct {
	http      *http.Client
	userAgent string
	mu        sync.Mutex
	last      time.Time
}

func New(userAgent string) *Client {
	return &Client{
		http:      &http.Client{Timeout: 10 * time.Second},
		userAgent: userAgent,
	}
}
func (c *Client) wait(ctx context.Context) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	falta := minInterval - time.Since(c.last)
	if falta > 0 {
		select {
		case <-time.After(falta):
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	c.last = time.Now()
	return nil
}

func (c *Client) getJSON(ctx context.Context, endpoint string, dst any) error {
	err := c.wait(ctx)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return fmt.Errorf("musicbrainz: criar requisicao: %w", err)
	}
	req.Header.Set("User-Agent", c.userAgent)
	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("musicbrainz: enviar requisicao: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound {
		return errNotFound
	}
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("musicbrainz: status %d", resp.StatusCode)
	}
	if err := json.NewDecoder(resp.Body).Decode(dst); err != nil {
		return fmt.Errorf("musicbrainz: ler resposta: %w", err)
	}
	return nil
}
