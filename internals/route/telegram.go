package route

import (
    "transi/internals/handler"

    "github.com/go-chi/chi"
)

func Telegram(r chi.Router, h *handler.TelegramHandler) {
    r.Route("/telegram", func(r chi.Router) {
        r.Post("/connect", h.Connect)
    })
}