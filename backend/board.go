// Sem funcao por enquanto

//modelo para lógica de negócio antes de enviar para o front ou salvar no banco.

package main // Changed package from models to main

import "time"

// Board representa um quadro do Kanban
type Board struct {
	ID          int       `db:"id" json:"id"`
	Title       string    `db:"title" json:"title"`
	Description string    `db:"description" json:"description,omitempty"` // string vazia se NULL
	OwnerID     *int      `db:"owner_id" json:"owner_id,omitempty"`       // ponteiro, nil se NULL
	CreatedAt   time.Time `db:"created_at" json:"created_at"`
}
