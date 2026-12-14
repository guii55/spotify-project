package spotify

import (
	"encoding/json"
	"os"
	"reflect"
	"testing"

	"github.com/guii55/music-library/internal/track"
)

func TestDecodeTrack(t *testing.T) {
	data, err := os.ReadFile("../../testdata/track.json")
	if err != nil {
		t.Fatalf("decodificar testdata: %v", err)
	}
	var tr apiTrack
	if err := json.Unmarshal(data, &tr); err != nil {
		t.Fatalf("decodificar: %v", err)
	}
	if tr.Name != "Creep" {
		t.Errorf("Name: %q, esperado %q", tr.Name, "Creep")
	}
	if tr.ID != "70LcF31zb1H0PyJoS1Sx1r" {
		t.Errorf("ID: %q, esperado %q", tr.ID, "70LcF31zb1H0PyJoS1Sx1r")
	}
	if tr.ExternalIDs.ISRC != "GBAYE9200070" {
		t.Errorf("ExternalIDs: %q, esperado %q", tr.ExternalIDs.ISRC, "GBAYE9200070")
	}
	if tr.Album.Name != "Pablo Honey" {
		t.Errorf("Album Name: %q, esperado %q", tr.Album.Name, "Pablo Honey")
	}
	if tr.Album.ReleaseDate != "1993-02-22" {
		t.Errorf("Album Release Date: %q, esperado %q", tr.Album.ReleaseDate, "1993-02-22")
	}
	if tr.DurationMs != 238640 {
		t.Errorf("DurationMs: %d, esperado %d", tr.DurationMs, 238640)
	}
	if len(tr.Album.Images) != 3 {
		t.Errorf("len(Album.Images) = %d, esperado %d", len(tr.Album.Images), 3)
	}
	if len(tr.Artists) != 1 {
		t.Fatalf("len(Artists) = %d, esperado %d", len(tr.Artists), 1)
	}
	if tr.Artists[0].Name != "Radiohead" {
		t.Errorf("Artists[0].Name = %q, esperado %q", tr.Artists[0].Name, "Radiohead")
	}

	if tr.Artists[0].ID != "4Z8W4fKeB5YxbusRsdQVPb" {
		t.Errorf("Artists[0].ID = %q, esperado %q", tr.Artists[0].ID, "4Z8W4fKeB5YxbusRsdQVPb")
	}

}

func TestDecodeSearch(t *testing.T) {
	data, err := os.ReadFile("../../testdata/search.json")
	if err != nil {
		t.Fatalf("ler testdata: %v", err)
	}
	var sr searchResponse
	if err := json.Unmarshal(data, &sr); err != nil {
		t.Fatalf("decodificar testdata: %v", err)
	}
	if len(sr.Tracks.Items) != 3 {
		t.Fatalf("len(Tracks.Items) = %d, esperado %d", len(sr.Tracks.Items), 3)
	}
	if sr.Tracks.Items[0].ID != "70LcF31zb1H0PyJoS1Sx1r" {
		t.Errorf("Tracks.Items[0].ID = %q, esperado %q", sr.Tracks.Items[0].ID, "70LcF31zb1H0PyJoS1Sx1r")
	}
	if sr.Tracks.Items[1].ID != "62J6RO53R6vNhOB6QXajFV" {
		t.Errorf("Tracks.Items[1].ID = %q, esperado %q", sr.Tracks.Items[1].ID, "62J6RO53R6vNhOB6QXajFV")
	}
	if sr.Tracks.Items[2].ID != "6JpjIy1M7oxvPJ3uVdUKTe" {
		t.Errorf("Tracks.Items[2].ID = %q, esperado %q", sr.Tracks.Items[2].ID, "6JpjIy1M7oxvPJ3uVdUKTe")
	}
}

func TestToTrack(t *testing.T) {
	data, err := os.ReadFile("../../testdata/track.json")
	if err != nil {
		t.Fatalf("decodificar testdata: %v", err)
	}
	var tr apiTrack
	if err := json.Unmarshal(data, &tr); err != nil {
		t.Fatalf("decodificar: %v", err)
	}
	want := track.Track{
		Title:       "Creep",
		Artist:      "Radiohead",
		Album:       "Pablo Honey",
		Year:        1993,
		SpotifyID:   "70LcF31zb1H0PyJoS1Sx1r",
		ArtistID:    "4Z8W4fKeB5YxbusRsdQVPb",
		AlbumArtURL: "https://i.scdn.co/image/ab67616d0000b273ec548c00d3ac2f10be73366d",
		DurationMs:  238640,
		ISRC:        "GBAYE9200070",
	}
	got := toTrack(tr)
	if !reflect.DeepEqual(got, want) {
		t.Errorf("toTrack = %+v, esperado %+v", got, want)
	}
}

func TestToTrackEmpty(t *testing.T) {
	got := toTrack(apiTrack{})
	want := track.Track{}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("toTrack = %+v, esperado %+v", got, want)
	}

}
