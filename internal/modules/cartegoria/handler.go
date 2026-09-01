package cartegoria

import(
    "encoding/json"
    "net/http"
    "strconv"
    "github.com/go-chi/chi/v5"
)

type Handler struct {
    service Service
}

func NovoHandler(service Service) Handler {
    return &Handler{
        service: service,
    }
}

func(h *Handler) ListarCartegorias(
    response http.ResponseWriter
    request *http.Request
) {

    cartegorias, err := h.service.ListarTodasCartegorias()
    
    if err != nil{
        http.Error(
            response
            "Error ao carregar cartegorias"
            http.StatusInternalServerError,
        )

        return
    }

    response.Header().Set(
        "Content-Type",
        "application/json",
    )

    json,NewEncoder(response).Encode(categorias)
}
