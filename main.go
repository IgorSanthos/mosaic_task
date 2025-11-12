package main

// IMPORTAÇAO DE BIBLIOTECAS
import (
	// SERVIDOR
	"context"        // controla como o servidor  vai parar de forma segura
	"os/signal"      // detecta que o servidor deve parar. fornece funções que permitem escutar sinais (interromper ctrl+c).

	//
	"log"            // log e servidor HTTP
	"net/http"       // log e servidor HTTP
	"os"			//fornece tipo e constantes (os.Signal, os.Interrupt).
	"time"

	// pacotes externos
	"github.com/go-chi/cors"
	"github.com/go-chi/chi/v5"                  
	"github.com/go-chi/chi/v5/middleware"

	// pacotes do projeto
	"github.com/you/mosaic_task/backend/db"			//Pasta db     
	"github.com/you/mosaic_task/backend/routes"		//Pasta routes

)

// SERVIDOR
func main() {
	// Inicializa o banco de dados e guarda a conexão
	db.InitDB("./mosaic_task.db")

	// Cria o roteador principal
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(30 * time.Second))

// ✅ Habilitar CORS
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins: []string{"http://localhost:5173"}, // Frontend
		AllowedMethods: []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders: []string{"Accept", "Authorization", "Content-Type"},
		ExposedHeaders: []string{"Link"},
		AllowCredentials: false,
		MaxAge:           300, // Cache por 5 minutos
	}))

//Ligação do sub-roteador ao roteador 
	// QUADROS 
	r.Mount("/api/boards", routes.NewBoardsRouter(db.DB))

	// LISTAS
	r.Mount("/api/lists", routes.NewListsRouter(db.DB))

	// CARDS
	r.Mount("/api/cards", routes.NewCardsRouter(db.DB))
	
	// COMMENTS
	r.Mount("/api/comments", routes.NewCommentsRouter(db.DB))

	// USERS
	r.Mount("/api/users", routes.NewUsersRouter(db.DB))


	// Endpoint de saúde (ver se o servidor esta funcionando)
	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"Servidor Ativo"}`))
	})

	// Configuração do servidor HTTP com graceful shutdown
	srv := &http.Server{
		Addr:    ":8080",
		Handler: r,
	}

	// Inicia o servidor
	go func() {
		log.Printf("🚀 Servidor API rodando em http://localhost%s", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("erro no servidor: %v", err)
		}
	}()

	// Espera sinal de interrupção (Ctrl+C)
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt)
	<-quit

	log.Println("⏳ Encerrando servidor...")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("erro no shutdown: %v", err)
	}
	log.Println("✅ Servidor encerrado com sucesso.")
}
