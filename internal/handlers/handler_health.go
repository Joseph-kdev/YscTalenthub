package handlers

import (
	"net/http"
	"ysc-talenthub/internal/app"
	"ysc-talenthub/internal/response"
)

type Handler struct {
	*app.AppConfig
}

func (app *Handler) HandlerReadiness(w http.ResponseWriter, r *http.Request) {
	app.Logger.Info("Server is running smoothly")
	response.RespondWithJSON(w, 200, struct{}{})
}