package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"go-balance-tracker-be/docs"
)

type DocsHandler struct{}

func NewDocsHandler() *DocsHandler {
	return &DocsHandler{}
}

func (h *DocsHandler) Register(r chi.Router) {
	docsMux := http.NewServeMux()
	docs.RegisterRoutes(docsMux)
	r.Mount("/", docsMux)
}
