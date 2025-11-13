package main // Changed package from routes to main

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"
	"github.com/go-chi/chi/v5"
	"github.com/jmoiron/sqlx"
)

// NewListsRouter cria o sub-roteador para /lists
func NewListsRouter(db *sqlx.DB) http.Handler {
	r := chi.NewRouter()

	// GET /lists - lista todas as listas
	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		var lists []List // Changed from models.List to List
		err := db.Select(&lists, "SELECT * FROM lists")
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		json.NewEncoder(w).Encode(lists)
	})

	// GET /lists/{id} - retorna uma lista específica
	r.Get("/{id}", func(w http.ResponseWriter, r *http.Request) {
		id, _ := strconv.Atoi(chi.URLParam(r, "id"))
		var list List // Changed from models.List to List
		err := db.Get(&list, "SELECT * FROM lists WHERE id = ?", id)
		if err != nil {
			http.Error(w, "Lista não encontrada", http.StatusNotFound)
			return
		}
		json.NewEncoder(w).Encode(list)
	})

	// POST /lists - cria uma nova lista
	r.Post("/", func(w http.ResponseWriter, r *http.Request) {
		var list List // Changed from models.List to List
		if err := json.NewDecoder(r.Body).Decode(&list); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		list.CreatedAt = time.Now()
		list.UpdatedAt = time.Now()

		res, err := db.Exec("INSERT INTO lists (board_id, title, created_at, updated_at) VALUES (?, ?, ?, ?)",
			list.BoardID, list.Title, list.CreatedAt, list.UpdatedAt)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		lastID, _ := res.LastInsertId()
		list.ID = int(lastID)
		json.NewEncoder(w).Encode(list)
	})

	// PUT /lists/{id} - atualiza uma lista
	r.Put("/{id}", func(w http.ResponseWriter, r *http.Request) {
		idStr := chi.URLParam(r, "id")
		id, err := strconv.Atoi(idStr)
		if err != nil {
			http.Error(w, "id inválido", http.StatusBadRequest)
			return
		}

		var payload struct {
			Title    *string `json:"title,omitempty"`
			BoardID  *int    `json:"board_id,omitempty"`
			Position *int    `json:"position,omitempty"` // 👈 novo campo
		}

		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			http.Error(w, "payload inválido: "+err.Error(), http.StatusBadRequest)
			return
		}

		// Atualiza só o que vier preenchido
		query := "UPDATE lists SET "
		args := []interface{}{}

		if payload.Title != nil {
			query += "title = ?, "
			args = append(args, *payload.Title)
		}
		if payload.BoardID != nil {
			query += "board_id = ?, "
			args = append(args, *payload.BoardID)
		}
		if payload.Position != nil {
			query += "position = ?, "
			args = append(args, *payload.Position)
		}

		// remove a última vírgula e adiciona WHERE
		query = query[:len(query)-2] + " WHERE id = ?"
		args = append(args, id)

		if _, err := db.Exec(query, args...); err != nil {
			http.Error(w, "erro ao atualizar lista: "+err.Error(), http.StatusInternalServerError)
			return
		}

		var updated List // Changed from models.List to List
		if err := db.Get(&updated, "SELECT * FROM lists WHERE id = ?", id); err != nil {
			http.Error(w, "erro ao buscar lista atualizada: "+err.Error(), http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(updated)
	})

	// DELETE /lists/{id} - deleta uma lista
	r.Delete("/{id}", func(w http.ResponseWriter, r *http.Request) {
		id, _ := strconv.Atoi(chi.URLParam(r, "id"))
		_, err := db.Exec("DELETE FROM lists WHERE id=?", id)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})

	return r
}
