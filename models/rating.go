package models

type Rating struct {
	ID        uint    `gorm:"primaryKey;autoIncrement"`
	UserID    int     `json:"user_id"`
	MovieID   int     `json:"movie_id"`
	Rating    float64 `json:"rating"`
	Timestamp int64   `json:"timestamp"`
}
