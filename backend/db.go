// Observações:
//
// Cria conexão com SQLite, ativa foreign_keys e aplica migrations básicas (tabelas).
// Usamos sqlx para facilitar StructScan e queries.
//
// PRAGMA foreign_keys = ON é importante para integridade referencial no SQLite.
//
// SetMaxOpenConns(1) evita problemas de concorrência típicos do SQLite (arquivo único).
package main

import (
	"log"
	"time"

	_ "modernc.org/sqlite"
	"github.com/jmoiron/sqlx"
)

var DB *sqlx.DB // Global DB connection

// InitDB abre a conexão e cria as tabelas essenciais se não existirem.
func InitDB(dataSource string) {
	db, err := sqlx.Open("sqlite", dataSource) // 👈 usa "sqlite" (modernc.org/sqlite)
	if err != nil {
		log.Fatalf("erro abrindo sqlite: %v", err)
	}

	// Ajustes recomendados para SQLite
	db.SetMaxOpenConns(1)                  // sqlite works best with 1 writer at a time
	db.SetConnMaxLifetime(time.Minute * 5) // evita travamentos por conexões antigas

	// Ativar foreign keys
	if _, err = db.Exec(`PRAGMA foreign_keys = ON;`); err != nil {
		log.Fatalf("erro ao ativar foreign_keys: %v", err)
	}

	// Schema inicial (migrations básicas)
	schema := `
CREATE TABLE IF NOT EXISTS users (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	username TEXT NOT NULL UNIQUE,
	email TEXT,
	display_name TEXT,
	created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
	updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS boards (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	title TEXT NOT NULL,
	description TEXT,
	owner_id INTEGER,
	created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
	updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
	FOREIGN KEY(owner_id) REFERENCES users(id) ON DELETE SET NULL
);

CREATE TABLE IF NOT EXISTS lists (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	board_id INTEGER NOT NULL,
	title TEXT NOT NULL,
	position INTEGER DEFAULT 0,
	created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
	updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
	FOREIGN KEY(board_id) REFERENCES boards(id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS cards (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	list_id INTEGER NOT NULL,
	title TEXT NOT NULL,
	description TEXT,
	position INTEGER DEFAULT 0,
	assignee_id INTEGER,
	created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
	updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
	FOREIGN KEY(list_id) REFERENCES lists(id) ON DELETE CASCADE,
	FOREIGN KEY(assignee_id) REFERENCES users(id) ON DELETE SET NULL
);

CREATE TABLE IF NOT EXISTS comments (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	card_id INTEGER NOT NULL,
	author_id INTEGER,
	body TEXT NOT NULL,
	created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
	updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
	FOREIGN KEY(card_id) REFERENCES cards(id) ON DELETE CASCADE,
	FOREIGN KEY(author_id) REFERENCES users(id) ON DELETE SET NULL
);
`


	if _, err = db.Exec(schema); err != nil {
		log.Fatalf("erro ao aplicar schema: %v", err)
	}

	DB = db
	log.Println("Banco de dados inicializado e pronto para uso!")
}
