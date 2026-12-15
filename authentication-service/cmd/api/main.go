package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"

	_ "github.com/lib/pq"
)

const webPort = "80"

type Config struct {
	DB *sql.DB
}

func main() {
	log.Println("Starting authentication service")

	// Connect to database
	dsn := os.Getenv("DSN")
	if dsn == "" {
		dsn = "host=localhost port=5432 user=postgres password=password dbname=users sslmode=disable timezone=UTC connect_timeout=5"
	}

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		log.Fatal("Cannot connect to postgres:", err)
	}

	err = db.Ping()
	if err != nil {
		log.Fatal("Cannot ping postgres:", err)
	}

	log.Println("Connected to postgres!")

	app := Config{DB: db}

	log.Printf("Starting authentication service on port %s", webPort)

	srv := &http.Server{
		Addr:    fmt.Sprintf(":%s", webPort),
		Handler: app.routes(),
	}

	err = srv.ListenAndServe()
	if err != nil {
		log.Panic(err)
	}
}
