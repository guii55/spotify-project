package spotify

import (
	"strconv"

	"github.com/guii55/music-library/internal/track"
)

type apiImage struct {
	URL string `json:"url"`
}
type apiArtist struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type apiAlbum struct {
	Name        string     `json:"name"`
	ReleaseDate string     `json:"release_date"`
	Images      []apiImage `json:"images"`
}

type apiTrack struct {
	ID          string      `json:"id"`
	Name        string      `json:"name"`
	DurationMs  int         `json:"duration_ms"`
	Artists     []apiArtist `json:"artists"`
	Album       apiAlbum    `json:"album"`
	ExternalIDs struct {
		ISRC string `json:"isrc"`
	} `json:"external_ids"`
}
type searchResponse struct {
	Tracks struct {
		Items []apiTrack `json:"items"`
	} `json:"tracks"`
}

func toTrack(t apiTrack) track.Track {
	out := track.Track{
		Title:      t.Name,
		DurationMs: t.DurationMs,
		SpotifyID:  t.ID,
		Album:      t.Album.Name,
		ISRC:       t.ExternalIDs.ISRC,
	}
	if len(t.Artists) > 0 {
		out.Artist = t.Artists[0].Name
		out.ArtistID = t.Artists[0].ID
	}
	if len(t.Album.Images) > 0 {
		out.AlbumArtURL = t.Album.Images[0].URL
	}
	if len(t.Album.ReleaseDate) >= 4 {
		year, err := strconv.Atoi(t.Album.ReleaseDate[:4])
		if err == nil {
			out.Year = year
		}
	}

	return out
}
