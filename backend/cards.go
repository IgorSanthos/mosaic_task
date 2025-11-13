package main // Changed package from routes to main

import (
    "encoding/json"
    "fmt"
    "log"
    "net/http"
    "strconv"
    "strings" // Added strings import for TrimSpace
    "time"

    "github.com/go-chi/chi/v5"
    "github.com/jmoiron/sqlx"
)


// NewCardsRouter configura todas as rotas de /cards
func NewCardsRouter(db *sqlx.DB) http.Handler {
	r := chi.NewRouter()

	// 🔹 GET /cards — retorna todos os cards (geral, para debug/admin)
	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		var cards []Card
		err := db.Select(&cards, "SELECT * FROM cards ORDER BY position ASC")
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		json.NewEncoder(w).Encode(cards)
	})

	// 🔹 GET /cards/list/{listId} — retorna todos os cards de uma lista específica
	r.Get("/list/{listId}", func(w http.ResponseWriter, r *http.Request) {
		listIdStr := chi.URLParam(r, "listId")
		listId, err := strconv.Atoi(listIdStr)
		if err != nil {
			http.Error(w, "list_id inválido", http.StatusBadRequest)
			return
		}

		var cards []Card
		err = db.Select(&cards, "SELECT * FROM cards WHERE list_id = ? ORDER BY position ASC", listId)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(cards)
	})

	// 🔹 POST /cards — cria um novo card
	r.Post("/", func(w http.ResponseWriter, r *http.Request) {
		var card Card // Changed from models.Card to Card
		if err := json.NewDecoder(r.Body).Decode(&card); err != nil {
			http.Error(w, "Erro ao decodificar JSON: "+err.Error(), http.StatusBadRequest)
			return
		}

		// ✅ Validação obrigatória
		if card.ListID == 0 {
			http.Error(w, "O campo list_id é obrigatório.", http.StatusBadRequest)
			return
		}
		card.Title = strings.TrimSpace(card.Title) // Added TrimSpace
		if card.Title == "" || len(card.Title) > 255 { // Added length validation
			http.Error(w, "O título do card é obrigatório e deve ter no máximo 255 caracteres.", http.StatusBadRequest)
			return
		}

		card.CreatedAt = time.Now()
		card.UpdatedAt = time.Now()

		res, err := db.Exec(
			"INSERT INTO cards (list_id, title, description, position, assignee_id, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?)",
			card.ListID, card.Title, card.Description, card.Position, card.AssigneeID, card.CreatedAt, card.UpdatedAt,
		)
		if err != nil {
			http.Error(w, "Erro ao inserir card: "+err.Error(), http.StatusInternalServerError)
			return
		}

		id, _ := res.LastInsertId()
		card.ID = int(id)

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(card)
	})

	// 🔹 PUT /cards/{id} — atualiza um card existente
	// 🔹 PUT /cards/{id} — atualiza um card existente (parcial)
    // 🔹 PUT /cards/{id} — atualiza um card existente (parcial)
    // 🔹 PUT /cards/{id} — atualização parcial e segura
    r.Put("/{id}", func(w http.ResponseWriter, r *http.Request) {
        idStr := chi.URLParam(r, "id")
        id, err := strconv.Atoi(idStr)
        if err != nil {
            http.Error(w, "ID do card inválido", http.StatusBadRequest)
            return
        }

        var incoming map[string]interface{}
        if err := json.NewDecoder(r.Body).Decode(&incoming); err != nil {
            http.Error(w, "Erro ao decodificar JSON: "+err.Error(), http.StatusBadRequest)
            return
        }

        log.Printf("[DEBUG] Requisição PUT /cards/%d com body: %+v", id, incoming)

        // Buscar o card atual
        var existing Card // Changed from models.Card to Card
        err = db.Get(&existing, "SELECT * FROM cards WHERE id = ?", id)
        if err != nil {
            log.Printf("[ERRO] Card %d não encontrado: %v", id, err)
            http.Error(w, "Card não encontrado", http.StatusNotFound)
            return
        }

        // Atualiza dinamicamente apenas o que veio
        if v, ok := incoming["title"].(string); ok { // Removed v != ""
            trimmedTitle := strings.TrimSpace(v) // Added TrimSpace
            if trimmedTitle != "" && len(trimmedTitle) <= 255 { // Added length validation
                existing.Title = trimmedTitle
            }
        }
        if v, ok := incoming["description"].(string); ok && v != "" {
            existing.Description = v
        }
        if v, ok := incoming["position"].(float64); ok {
            existing.Position = int(v)
        }
        if v, ok := incoming["list_id"].(float64); ok {
            existing.ListID = int(v)
        }
        if v, ok := incoming["assignee_id"].(float64); ok {
            tmp := int(v)
            existing.AssigneeID = &tmp
        }

        existing.UpdatedAt = time.Now()

        log.Printf("[DEBUG] Atualizando card %d => %+v", id, existing)

        _, err = db.Exec(`
            UPDATE cards
            SET title = ?, description = ?, position = ?, assignee_id = ?, list_id = ?, updated_at = ?
            WHERE id = ?`,
            existing.Title, existing.Description, existing.Position,
            existing.AssigneeID, existing.ListID, existing.UpdatedAt, id,
        )

        if err != nil {
            log.Printf("[ERRO SQL] Falha ao atualizar card %d: %v", id, err)
            http.Error(w, fmt.Sprintf("Erro ao atualizar card: %v", err), http.StatusInternalServerError)
            return
        }

        w.Header().Set("Content-Type", "application/json")
        json.NewEncoder(w).Encode(existing)
    })




	// 🔹 DELETE /cards/{id} — exclui um card
	r.Delete("/{id}", func(w http.ResponseWriter, r *http.Request) {
		idStr := chi.URLParam(r, "id")
		id, err := strconv.Atoi(idStr)
		if err != nil {
			http.Error(w, "ID do card inválido", http.StatusBadRequest)
			return
		}

		_, err = db.Exec("DELETE FROM cards WHERE id=?", id)
		if err != nil {
			http.Error(w, "Erro ao deletar card: "+err.Error(), http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusNoContent)
	})

	// 🔹 PUT /cards/order — atualiza a posição de múltiplos cards
	r.Put("/order", func(w http.ResponseWriter, r *http.Request) {
		var cards []struct {
			ID       int `json:"id"`
			Position int `json:"position"`
		}

		if err := json.NewDecoder(r.Body).Decode(&cards); err != nil {
			http.Error(w, "JSON inválido: "+err.Error(), http.StatusBadRequest)
			return
		}

		tx, err := db.Begin()
		if err != nil {
			http.Error(w, "Erro ao iniciar transação: "+err.Error(), http.StatusInternalServerError)
			return
		}

		for _, c := range cards {
			_, err := tx.Exec("UPDATE cards SET position=? WHERE id=?", c.Position, c.ID)
			if err != nil {
				tx.Rollback()
				http.Error(w, "Erro ao atualizar ordem dos cards: "+err.Error(), http.StatusInternalServerError)
				return
			}
		}

		if err := tx.Commit(); err != nil {
			http.Error(w, "Erro ao confirmar transação: "+err.Error(), http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusNoContent)
	})

	return r
}
