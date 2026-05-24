package config

import (
	"database/sql"
	"log"
	"time"

	"github.com/ManadaIA/manadaia-ai/cmd/pkg/db"
	_ "github.com/lib/pq"
)

type DbConfig struct {
	dsn string
}

func NewDbConfig(dsn string) *DbConfig {
	return &DbConfig{dsn: dsn}
}

var DB *sql.DB

func (dc *DbConfig) Connect() *db.Queries {
	if dc.dsn == "" {
		log.Fatal("DB_SOURCE não definida no .env")
	}
 
	conn, err := sql.Open("postgres", dc.dsn)
	if err != nil {
		log.Fatalf("erro ao abrir conexão: %v", err)
	}
 
	conn.SetMaxOpenConns(10)
	conn.SetMaxIdleConns(5)
	conn.SetConnMaxLifetime(5 * time.Minute)
 
	if err := conn.Ping(); err != nil {
		log.Fatalf("erro ao conectar ao Supabase: %v", err)
	}
 
	log.Println("Conectado ao Supabase")
 
	DB = conn
	return db.New(conn)
}

func (dc *DbConfig) Close() {
	if DB != nil {
		DB.Close()
		log.Println("conexão com o banco encerrada")
	}
}