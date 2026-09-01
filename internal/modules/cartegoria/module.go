package cartegoria

import (
    "github.com/jackc/pgx/v5/pgxpool"
    "github.com/go-chi/chi/v5"
)

func NewRegisterModule(db *pgxpool, router chi.Router) {
    repository := NewRepository(db)
    service := NewService(repository)
    handler := NewHandler

    router.Get("/cartegorias", handler.ListarCartegorias,)
    router.Get("/cartegorias", handler.CadastrarCartegorias,)
}