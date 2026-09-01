package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	p "basico-crud-go/internal/modules/cartegoria"
)

func main() {
	url := os.Getenv("DATABASE_URL")
	db, err := pgxpool.New(context.Background(), url)

	if err != nil {
		log.Fatal("Erro de conexão", err)
	}

	defer db.Close()

    repository = cartegoria.NewRepository(db)
	service := cartegoria.Service(repository)
	Handler := cartegoria.NewHandler(service)

	router := chi.NewRouter()

	router.Get("/cartegoria", handler.ListarCartegorias,)

	log.Println(
		"Servidor executado em http://localhost:8081",
	)

	err = http.ListenAndService(
		"8081",
		router,
	)

	if err != nil {
		log.Fatal(err)
	}

}