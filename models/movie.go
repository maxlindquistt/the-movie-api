package models

type Movie struct {
	ID                  int `gorm:"primaryKey;autoIncrement"`
	Title               string
	Overview            string
	ReleaseDate         string
	Runtime             float64
	Budget              float64
	Revenue             float64
	VoteAverage         float64
	VoteCount           int
	OriginalLanguage    string
	IMDBID              string
	ProductionCompanies string
	Genres              string
}
