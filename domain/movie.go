package domain

type Movie struct {
	Id       int
	Title    string
	Year     int
	Director string
}

type MovieError struct {
	ID    int
	Error string
}

type LoadMoviesResponse struct {
	Movies []Movie
	Errors []MovieError
}
