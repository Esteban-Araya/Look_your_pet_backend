package domain

import (
	"time"
)

type CreatePublicationModel struct {
	UserID    int       `json:"-" `
	Content   string    `json:"content"  validate:"min=10, max=1000"`
	Longitude float64   `json:"longitude" validate:"nonzero"`
	Latitude  float64   `json:"latitude" validate:"nonzero"`
	CreatedAt time.Time `json:"-"`
}

type GetPublication struct {
	ID        int       `json:"id"`
	UserID    int       `json:"user_id"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"time"`
}

type PublicationUpdate struct {
	ID              int    `json:"id"`
	UserID          int    `json:"-"`
	PublicationName string `json:"username"`
	Content         string `json:"content"`
}
