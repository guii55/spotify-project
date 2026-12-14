package musicbrainz

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"sync"
	"time"
)

const baseURL = "https://musicbrainz.org/ws/2"
const minInterval = time.Second
const maxGenres = 5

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
func topGenres(all []genre) []string {
	sort.SliceStable(all, func(i, j int) bool {
		return all[i].Count > all[j].Count
	})

	names := make([]string, 0, maxGenres)
	for _, g := range all {
		if len(names) == maxGenres {
			break
		}
		names = append(names, strings.ToLower(g.Name))
	}
	return names

}

func (c *Client) Genres(ctx context.Context, isrc string) ([]string, error) {
	empty := make([]string, 0)
	if isrc == "" {
		return empty, nil
	}
	var ir isrcResponse
	endpoint := baseURL + "/isrc/" + url.PathEscape(isrc) + "?inc=artists&fmt=json"
	err := c.getJSON(ctx, endpoint, &ir)
	if errors.Is(err, errNotFound) {
		return empty, nil
	}
	if err != nil {
		return nil, err
	}
	if len(ir.Recordings) == 0 || len(ir.Recordings[0].ArtistCredit) == 0 {
		return empty, nil
	}
	mbid := ir.Recordings[0].ArtistCredit[0].Artist.ID
	var ar artistResponse
	endpoint = baseURL + "/artist/" + url.PathEscape(mbid) + "?inc=genres&fmt=json"
	err = c.getJSON(ctx, endpoint, &ar)
	if errors.Is(err, errNotFound) {
		return empty, nil
	}
	if err != nil {
		return nil, err
	}
	return topGenres(ar.Genres), nil
}
