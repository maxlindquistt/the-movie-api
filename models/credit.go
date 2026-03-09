package models

type Credit struct {
	ID   int `gorm:"primaryKey"`
	Cast string
	Crew string
}
