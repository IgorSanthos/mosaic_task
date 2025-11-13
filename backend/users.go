package main // Changed package from routes to main

import (
    "encoding/json"
    "net/http"
    "strconv"
    "time"
    "github.com/go-chi/chi/v5"
    "github.com/jmoiron/sqlx"
)

func NewUsersRouter(db *sqlx.DB) http.Handler {
    r := chi.NewRouter()

    // GET /api/users - lista todos os usuários
    r.Get("/", func(w http.ResponseWriter, r *http.Request) {
        var users []User // Changed from models.User to User
        err := db.Select(&users, "SELECT * FROM users")
        if err != nil {
            http.Error(w, err.Error(), http.StatusInternalServerError)
            return
        }
        json.NewEncoder(w).Encode(users)
    })

    // GET /api/users/{id} - pega usuário por ID
    r.Get("/{id}", func(w http.ResponseWriter, r *http.Request) {
        id, _ := strconv.Atoi(chi.URLParam(r, "id"))
        var user User // Changed from models.User to User
        err := db.Get(&user, "SELECT * FROM users WHERE id = ?", id)
        if err != nil {
            http.Error(w, err.Error(), http.StatusNotFound)
            return
        }
        json.NewEncoder(w).Encode(user)
    })

    // POST /api/users - cria novo usuário
    r.Post("/", func(w http.ResponseWriter, r *http.Request) {
        var user User // Changed from models.User to User
        if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
            http.Error(w, err.Error(), http.StatusBadRequest)
            return
        }
        now := time.Now()
        user.CreatedAt = now
        user.UpdatedAt = now

        res, err := db.Exec(
            "INSERT INTO users (username, email, display_name, created_at, updated_at) VALUES (?, ?, ?, ?, ?)",
            user.Username, user.Email, user.DisplayName, user.CreatedAt, user.UpdatedAt,
        )
        if err != nil {
            http.Error(w, err.Error(), http.StatusInternalServerError)
            return
        }
        id, _ := res.LastInsertId()
        user.ID = int(id)
        json.NewEncoder(w).Encode(user)
    })

    // PUT /api/users/{id} - atualiza usuário
    r.Put("/{id}", func(w http.ResponseWriter, r *http.Request) {
        id, _ := strconv.Atoi(chi.URLParam(r, "id"))
        var user User // Changed from models.User to User
        if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
            http.Error(w, err.Error(), http.StatusBadRequest)
            return
        }
        user.UpdatedAt = time.Now()
        _, err := db.Exec(
            "UPDATE users SET username = ?, email = ?, display_name = ?, updated_at = ? WHERE id = ?",
            user.Username, user.Email, user.DisplayName, user.UpdatedAt, id,
        )
        if err != nil {
            http.Error(w, err.Error(), http.StatusInternalServerError)
            return
        }
        user.ID = id
        json.NewEncoder(w).Encode(user)
    })

    // DELETE /api/users/{id} - deleta usuário
    r.Delete("/{id}", func(w http.ResponseWriter, r *http.Request) {
        id, _ := strconv.Atoi(chi.URLParam(r, "id"))
        _, err := db.Exec("DELETE FROM users WHERE id = ?", id)
        if err != nil {
            http.Error(w, err.Error(), http.StatusInternalServerError)
            return
        }
        w.WriteHeader(http.StatusNoContent)
    })

    return r
}
