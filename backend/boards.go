package main // Changed package from routes to main

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"
	"time"
	"github.com/go-chi/chi/v5"
	"github.com/jmoiron/sqlx"
)

// NewBoardsRouter cria o SubRoteador para Boards
func NewBoardsRouter(db *sqlx.DB) http.Handler {
	r := chi.NewRouter()

	// GET /api/boards -> lista todos os quadros
	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		boards := []Board{} // Changed from models.Board to Board
		err := db.Select(&boards, 
		`SELECT
		 	id, 
			title, 
			COALESCE(description, '') AS description, 
			owner_id, 
			created_at 
		FROM boards 
		ORDER BY id DESC`)
		if err != nil {
			http.Error(w, "erro ao listar boards: "+err.Error(), http.StatusInternalServerError)
			return
		}
		writeJSON(w, boards, http.StatusOK)
	})

	// GET /api/boards/{id} -> traz board por id
	r.Get("/{id}", func(w http.ResponseWriter, r *http.Request) {
		idStr := chi.URLParam(r, "id")
		id, err := strconv.Atoi(idStr)
		if err != nil {
			http.Error(w, "id inválido", http.StatusBadRequest)
			return
		}

		var board Board // Changed from models.Board to Board
		err = db.Get(&board, `
		SELECT
		 	id, 
		 	title, 
		 	COALESCE(description, '') AS description,  
		 	owner_id, 
		 	created_at 
		FROM boards 
		WHERE id = ?
		`, id)
		if err != nil {
			if err == sql.ErrNoRows {
				http.Error(w, "board não encontrado", http.StatusNotFound)
				return
			}
			http.Error(w, "erro ao obter board: "+err.Error(), http.StatusInternalServerError)
			return
		}
		writeJSON(w, board, http.StatusOK)
	})

	// POST /api/boards -> cria novo board
	r.Post("/", func(w http.ResponseWriter, r *http.Request) {
		var payload struct {
			Title       string `json:"title"`
			Description string `json:"description,omitempty"`
			OwnerID     *int   `json:"owner_id,omitempty"`
		}

		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			http.Error(w, "payload inválido: "+err.Error(), http.StatusBadRequest)
			return
		}
		if payload.Title == "" {
			http.Error(w, "campo title é obrigatório", http.StatusBadRequest)
			return
		}

		now := time.Now()
		res, err := db.Exec(
			"INSERT INTO boards (title, description, owner_id, created_at) VALUES (?, ?, ?, ?)",
			payload.Title,                        // 👈 FALTAVA ESTE ARGUMENTO!
			nullString(payload.Description),
			nullIntPointer(payload.OwnerID),
			now,
		)
		if err != nil {
			http.Error(w, "erro ao criar board: "+err.Error(), http.StatusInternalServerError)
			return
		}
		lastID, _ := res.LastInsertId()

		var board Board // Changed from models.Board to Board
		_ = db.Get(&board, "SELECT id, title, description, owner_id, created_at FROM boards WHERE id = ?", lastID)
		writeJSON(w, board, http.StatusCreated)
	})

// ATUALIZAR ***************************** PUT /api/boards/{id}
	r.Put("/{id}", func(w http.ResponseWriter, r *http.Request) {
		idStr := chi.URLParam(r, "id")
		id, err := strconv.Atoi(idStr)
		if err != nil {
			http.Error(w, "id inválido", http.StatusBadRequest)
			return
		}

		var payload struct {
			Title       *string `json:"title,omitempty"`
			Description *string `json:"description,omitempty"`
			OwnerID     *int    `json:"owner_id,omitempty"`
		}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			http.Error(w, "payload inválido: "+err.Error(), http.StatusBadRequest)
			return
		}

		// Busca atual
		var current Board // Changed from models.Board to Board
		if err := db.Get(&current, "SELECT id, title, COALESCE(description, '') AS description, owner_id, created_at FROM boards WHERE id = ?", id); err != nil {
			if err == sql.ErrNoRows {
				http.Error(w, "board não encontrado", http.StatusNotFound)
				return
			}
			http.Error(w, "erro ao obter board: "+err.Error(), http.StatusInternalServerError)
			return
		}

		// Decide novos valores
		newTitle := current.Title
		if payload.Title != nil {
			newTitle = *payload.Title
		}
		var newDesc sql.NullString
		if payload.Description != nil {
			newDesc = sql.NullString{String: *payload.Description, Valid: true}
		} else {
			newDesc = sql.NullString{Valid: false}
		}
		var newOwner sql.NullInt64
		if payload.OwnerID != nil {
			newOwner = sql.NullInt64{Int64: int64(*payload.OwnerID), Valid: true}
		} else {
			newOwner = sql.NullInt64{Valid: false}
		}

		_, err = db.Exec("UPDATE boards SET title = ?, description = ?, owner_id = ? WHERE id = ?",
			newTitle, newDesc, newOwner, id)
		if err != nil {
			http.Error(w, "erro ao atualizar board: "+err.Error(), http.StatusInternalServerError)
			return
		}

		var board Board // Changed from models.Board to Board
		_ = db.Get(&board, "SELECT id, title, COALESCE(description, '') AS description, owner_id, created_at FROM boards WHERE id = ?", id)
		writeJSON(w, board, http.StatusOK)
		})

// DELETE **************************** /api/boards/{id} -> deleta board
	r.Delete("/{id}", func(w http.ResponseWriter, r *http.Request) {
		idStr := chi.URLParam(r, "id")
		id, err := strconv.Atoi(idStr)
		if err != nil {
			http.Error(w, "id inválido", http.StatusBadRequest)
			return
		}

		_, err = db.Exec("DELETE FROM boards WHERE id = ?", id)
		if err != nil {
			http.Error(w, "erro ao deletar board: "+err.Error(), http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})

	return r
}

// helper: escreve JSON
func writeJSON(w http.ResponseWriter, v interface{}, status int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// helpers para valores nulos
func nullString(s string) sql.NullString {
	if s == "" {
		return sql.NullString{Valid: false}
	}
	return sql.NullString{String: s, Valid: true}
}

func nullIntPointer(p *int) sql.NullInt64 {
	if p == nil {
		return sql.NullInt64{Valid: false}
	}
	return sql.NullInt64{Int64: int64(*p), Valid: true}
}
