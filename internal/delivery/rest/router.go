package rest

import (
	"log/slog"
	"net/http"

	"be-ams-sv/internal/delivery/rest/handler"
	"be-ams-sv/internal/delivery/rest/middleware"
)

func NewRouter(health *handler.HealthHandler, article *handler.ArticleHandler, corsOrigin string) http.Handler {
	mux := http.NewServeMux()
	health.RegisterRoutes(mux)
	article.RegisterRoutes(mux)
	return middleware.Logging(slog.Default(), middleware.CORS(corsOrigin, mux))
}
