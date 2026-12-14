package track

import (
	"fmt"
	"time"
)

type Track struct {
	ID          int64     `json:"id"` //atribuido pelo storage, zero antes de salvar
	Title       string    `json:"title"`
	Artist      string    `json:"artist"`
	Album       string    `json:"album"`
	Year        int       `json:"year"`
	Rating      int       `json:"rating"` //0 = sem nota; 1 a 5
	SpotifyID   string    `json:"spotify_id"`
	ArtistID    string    `json:"artist_id"`
	AlbumArtURL string    `json:"album_art_url"`
	DurationMs  int       `json:"duration_ms"`
	Genres      []string  `json:"genres"`
	ISRC        string    `json:"isrc"`
	CreatedAt   time.Time `json:"created_at"`
}

func (t Track) Validate() error {
	if t.Title == "" {
		return fmt.Errorf("title is required: %w", ErrInvalid)
	}
	if t.Artist == "" {
		return fmt.Errorf("artist is required: %w", ErrInvalid)
	}

	if t.Year != 0 {
		if t.Year < 1900 || t.Year > time.Now().Year()+1 {
			return fmt.Errorf("year %d out of range: %w", t.Year, ErrInvalid)
		}
	}
	if t.Rating < 0 || t.Rating > 5 {
		return fmt.Errorf("rating %d out of range (0-5): %w", t.Rating, ErrInvalid)
	}
	return nil
}
