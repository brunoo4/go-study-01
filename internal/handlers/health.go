package handlers

import (
	"go-study-01/internal/response"
	"net/http"
)

func Health(w http.ResponseWriter, r *http.Request) {
	response.JSON(w, http.StatusOK, map[string]any{"status": "ok"})
}
