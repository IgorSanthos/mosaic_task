package models

import "time"

type Card struct {
    ID          int       `db:"id" json:"id"`
    ListID      int       `db:"list_id" json:"list_id"`
    Title       string    `db:"title" json:"title"`
    Description string    `db:"description" json:"description"`
    Position    int       `db:"position" json:"position"`
    AssigneeID  *int      `db:"assignee_id" json:"assignee_id"` // pode ser NULL
    CreatedAt   time.Time `db:"created_at" json:"created_at"`
    UpdatedAt   time.Time `db:"updated_at" json:"updated_at"`
}
