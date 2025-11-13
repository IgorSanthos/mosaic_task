package main // Changed package from models to main

import "time"

// List representa uma lista dentro de um Board
type List struct {
    ID        int       `db:"id" json:"id"`
    BoardID   int       `db:"board_id" json:"board_id"`
    Title     string    `db:"title" json:"title"`
	Position  int       `db:"position" json:"position"`
    CreatedAt time.Time `db:"created_at" json:"created_at"`
    UpdatedAt time.Time `db:"updated_at" json:"updated_at"`
}
