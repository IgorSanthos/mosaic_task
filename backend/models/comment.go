package models

import "time"

type Comment struct {
    ID       int       `db:"id" json:"id"`
    CardID   int       `db:"card_id" json:"card_id"`
    AuthorID *int      `db:"author_id" json:"author_id"` // pode ser NULL
    Body     string    `db:"body" json:"body"`
    CreatedAt time.Time `db:"created_at" json:"created_at"`
    UpdatedAt time.Time `db:"updated_at" json:"updated_at"`
}
