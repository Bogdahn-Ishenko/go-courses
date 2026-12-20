package domain

type Movie struct {
	Id              int
	Title           string
	Year            int
	Director        string
	Genre           *string
	DurationMinutes *int
	WikidataID      *string
	PosterImageURL  *string
	Ratings         *float64
}

type MovieError struct {
	ID    int
	Error string
}

type LoadMoviesResponse struct {
	Movies []Movie
	Errors []MovieError
}
