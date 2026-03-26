package main

import (
	"net/http"

	"github.com/AmmrFX/go-prod-workflow/internal/handler"
)

func main() {
	http.HandleFunc("/health", handler.HealthHandler)
	http.ListenAndServe(":8080",nil)
}
