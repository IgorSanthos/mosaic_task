package main // Changed package from routes to main

import (
    "encoding/json"
    "net/http"
    "strconv"
    "time"
    "github.com/go-chi/chi/v5"
    "github.com/jmoiron/sqlx"
)

func NewCommentsRouter(db *sqlx.DB) http.Handler {
    r := chi.NewRouter()

    // GET comments for a card
    r.Get("/card/{cardId}", func(w http.ResponseWriter, r *http.Request) {
        cardIdStr := chi.URLParam(r, "cardId")
        cardId, err := strconv.Atoi(cardIdStr)
        if err != nil {
            http.Error(w, "Invalid card ID", http.StatusBadRequest)
            return
        }

        var comments []Comment // Changed from models.Comment to Comment
        err = db.Select(&comments, "SELECT * FROM comments WHERE card_id = ? ORDER BY created_at ASC", cardId)
        if err != nil {
            http.Error(w, err.Error(), http.StatusInternalServerError)
            return
        }

        json.NewEncoder(w).Encode(comments)
    })

    // POST create comment
    r.Post("/", func(w http.ResponseWriter, r *http.Request) {
        var comment Comment // Changed from models.Comment to Comment
        if err := json.NewDecoder(r.Body).Decode(&comment); err != nil {
            http.Error(w, err.Error(), http.StatusBadRequest)
            return
        }

        comment.CreatedAt = time.Now()
        comment.UpdatedAt = time.Now()

        res, err := db.Exec(
            "INSERT INTO comments (card_id, author_id, body, created_at, updated_at) VALUES (?, ?, ?, ?, ?)",
            comment.CardID, comment.AuthorID, comment.Body, comment.CreatedAt, comment.UpdatedAt,
        )
        if err != nil {
            http.Error(w, err.Error(), http.StatusInternalServerError)
            return
        }

        id, _ := res.LastInsertId()
        comment.ID = int(id)
        json.NewEncoder(w).Encode(comment)
    })

    // PUT update comment
    r.Put("/{id}", func(w http.ResponseWriter, r *http.Request) {
        idStr := chi.URLParam(r, "id")
        id, err := strconv.Atoi(idStr)
        if err != nil {
            http.Error(w, "Invalid comment ID", http.StatusBadRequest)
            return
        }

        var comment Comment // Changed from models.Comment to Comment
        if err := json.NewDecoder(r.Body).Decode(&comment); err != nil {
            http.Error(w, err.Error(), http.StatusBadRequest)
            return
        }

        comment.UpdatedAt = time.Now()
        _, err = db.Exec(
            "UPDATE comments SET body=?, updated_at=? WHERE id=?",
            comment.Body, comment.UpdatedAt, id,
        )
        if err != nil {
            http.Error(w, err.Error(), http.StatusInternalServerError)
            return
        }

        comment.ID = id
        json.NewEncoder(w).Encode(comment)
    })

    // DELETE comment
    r.Delete("/{id}", func(w http.ResponseWriter, r *http.Request) {
        idStr := chi.URLParam(r, "id")
        id, err := strconv.Atoi(idStr)
        if err != nil {
            http.Error(w, "Invalid comment ID", http.StatusBadRequest)
            return
        }

        _, err = db.Exec("DELETE FROM comments WHERE id=?", id)
        if err != nil {
            http.Error(w, err.Error(), http.StatusInternalServerError)
            return
        }

        w.WriteHeader(http.StatusNoContent)
    })

    return r
}
