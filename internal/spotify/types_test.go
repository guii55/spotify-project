package spotify

import (
	"encoding/json"
	"os"
	"testing"
)

func TestDecodeTrack(t *testing.T) {
	data, err := os.ReadFile("../../testdata/track.json")
	if err != nil {
		t.Fatalf("ler testdata: %v", err)
	}
	var tr apiTrack
	if err := json.Unmarshal(data, &tr); err != nil {
		t.Fatalf("decodificar: %v", err)
	}
	if tr.Name != "Creep" {
		t.Errorf("Name =%q, esperado %q", tr.Name, "Creep")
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

}
