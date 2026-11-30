package spotify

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
