package musicbrainz

type genre struct {
	Name  string `json:"name"`
	Count int    `json:"count"`
}

type artistRef struct {
	ID string `json:"id"`
}

type artistResponse struct {
	Genres []genre `json:"genres"`
}
type artistCredit struct {
	Artist artistRef `json:"artist"`
}
type recording struct {
	ArtistCredit []artistCredit `json:"artist-credit"`
}
type isrcResponse struct {
	Recordings []recording `json:"recordings"`
}
