package spotify

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/guii55/music-library/internal/track"
)

func newTestClient(t *testing.T) *Client {
	t.Helper()
	id := os.Getenv("SPOTIFY_CLIENT_ID")
	secret := os.Getenv("SPOTIFY_CLIENT_SECRET")
	if id == "" || secret == "" {
		t.Skip("SPOTIFY_CLIENT_ID ou SPOTIFY_CLIENT_SECRET nao definidas; pulando teste de integracao")
	}
	return New(id, secret)
}
func TestGetToken(t *testing.T) {
	c := newTestClient(t)
	first, err := c.getToken(context.Background())
	if err != nil {
		t.Fatalf("getToken: %v", err)
	}
	if first == "" {
		t.Fatal("getToken devolveu token vazio")
	}
	second, err := c.getToken(context.Background())
	if err != nil {
		t.Fatalf("getToken (segunda chamada): %v", err)
	}
	if second != first {
		t.Error("segunda chamada nao usou o cache: token diferente")
	}
}

func TestGetTrack(t *testing.T) {
	c := newTestClient(t)
	got, err := c.GetTrack(context.Background(), "70LcF31zb1H0PyJoS1Sx1r")
	if err != nil {
		t.Fatalf("GetTrack: %v", err)
	}
	if got.Title != "Creep" {
		t.Errorf("Title: %q, esperado %q", got.Title, "Creep")
	}
	if got.Artist != "Radiohead" {
		t.Errorf("Artist: %q, esperado %q", got.Artist, "Radiohead")
	}
	if got.SpotifyID != "70LcF31zb1H0PyJoS1Sx1r" {
		t.Errorf("SpotifyID: %q, esperado %q", got.SpotifyID, "70LcF31zb1H0PyJoS1Sx1r")
	}
}
func TestGetTrackNotFound(t *testing.T) {
	c := newTestClient(t)
	_, err := c.GetTrack(context.Background(), "0000000000000000000000")
	if !errors.Is(err, track.ErrNotFound) {
		t.Errorf("GetTrack com ID inexistente: erro = %v, esperado ErrNotFound", err)
	}
}

func TestSearch(t *testing.T) {
	c := newTestClient(t)
	got, err := c.Search(context.Background(), "radiohead creep", 3)
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	if len(got) != 3 {
		t.Fatalf("len(got) = %d, esperado %d", len(got), 3)
	}
	for i, tr := range got {
		if tr.Title == "" || tr.SpotifyID == "" {
			t.Errorf("got[%d] veio vazia: %+v", i, tr)
		}
	}
}
