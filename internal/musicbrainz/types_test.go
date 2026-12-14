package musicbrainz

import (
	"encoding/json"
	"os"
	"slices"
	"testing"
)

func TestDecodeISRC(t *testing.T) {
	data, err := os.ReadFile("../../testdata/mb_isrc.json")
	if err != nil {
		t.Fatalf("decodificar testdata: %v", err)
	}
	var resp isrcResponse
	if err := json.Unmarshal(data, &resp); err != nil {
		t.Fatalf("decodificar: %v", err)
	}
	if len(resp.Recordings) != 2 {
		t.Fatalf("len de resp.Recordings = %v, esperado 2", len(resp.Recordings))
	}
	if len(resp.Recordings[0].ArtistCredit) != 1 {
		t.Fatalf("len de resp.Recordings[0].ArtistCredit = %v, esperado 1", len(resp.Recordings[0].ArtistCredit))
	}
	if resp.Recordings[0].ArtistCredit[0].Artist.ID != "a74b1b7f-71a5-4011-9441-d0b5e4122711" {
		t.Errorf("resp.Recordings[0].ArtistCredit[0].Artist.ID = %v, esperado a74b1b7f-71a5-4011-9441-d0b5e4122711", resp.Recordings[0].ArtistCredit[0].Artist.ID)
	}

}

func TestDecodeArtist(t *testing.T) {
	data, err := os.ReadFile("../../testdata/mb_artist.json")
	if err != nil {
		t.Fatalf("decodificar testdata: %v", err)
	}
	var resp artistResponse
	if err := json.Unmarshal(data, &resp); err != nil {
		t.Fatalf("decodificar: %v", err)
	}
	if len(resp.Genres) != 18 {
		t.Fatalf("len de resp.Genres = %v, esperado 18", len(resp.Genres))
	}
	for i, g := range resp.Genres {
		if g.Name == "" || g.Count <= 0 {
			t.Errorf("Genres[%d] invalido: %+v", i, g)
		}
	}
}

func TestTopGenres(t *testing.T) {
	data, err := os.ReadFile("../../testdata/mb_artist.json")
	if err != nil {
		t.Fatalf("decodificar testdata: %v", err)
	}
	var resp artistResponse
	if err := json.Unmarshal(data, &resp); err != nil {
		t.Fatalf("decodificar: %v", err)
	}
	got := topGenres(resp.Genres)
	want := []string{"alternative rock", "art rock", "rock", "electronic", "experimental rock"}

	if !slices.Equal(got, want) {
		t.Errorf("topGenres = %q, esperado %q", got, want)
	}
}
