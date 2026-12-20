package console

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/spf13/cobra"

	"be-ams-sv/internal/config"
	"be-ams-sv/internal/database"
	"be-ams-sv/internal/delivery/rest"
	"be-ams-sv/internal/delivery/rest/handler"
	"be-ams-sv/internal/modules/article/repository"
	"be-ams-sv/internal/modules/article/service"
)

func newServerCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "server",
		Short: "Start the API",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return runServer(cmd.Context())
		},
	}
}

func runServer(ctx context.Context) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	db, err := database.Open(ctx, cfg, cfg.DBName)
	if err != nil {
		return err
	}
	defer db.Close()

	articleService := service.NewArticleService(repository.NewArticleRepository(db))
	router := rest.NewRouter(handler.NewHealthHandler(db), handler.NewArticleHandler(articleService), cfg.CORSOrigin)

	srv := &http.Server{
		Addr:              ":" + cfg.AppPort,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
	}

	serveErr := make(chan error, 1)
	go func() {
		slog.Info("server listening", "addr", srv.Addr)
		serveErr <- srv.ListenAndServe()
	}()

	select {
	case err := <-serveErr:
		return err
	case <-ctx.Done():
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return srv.Shutdown(shutdownCtx)
}
