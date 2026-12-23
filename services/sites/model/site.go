package model

import "time"

type Site struct {
	ID        int       `json:"id"`
	OwnerID   *int      `json:"-"`
	Name      string    `json:"name"`
	URL       string    `json:"url"`
	Enabled   bool      `json:"enabled"`
	CreatedAt time.Time `json:"created_at"`
}
