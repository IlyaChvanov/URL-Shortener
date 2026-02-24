package main

import (
	"awesomeProject/internal/config"
	"awesomeProject/internal/domain"
	"awesomeProject/internal/httpserver/handlers"
	"awesomeProject/internal/httpserver/middleware/mvlogger"
	"awesomeProject/internal/repository/postgres"
	"database/sql"
	"log/slog"
	"net/http"
	"os"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/pressly/goose/v3"
	"github.com/ydb-platform/ydb-go-sdk/v3/log"
)

func main() {
	cfg := config.MustLoad()

	logger := setupLogger(cfg.Env)
	logger.Info("starting application", slog.String("env", cfg.Env))
	logger.Debug("debug messages are enabled")

	db, err := postgres.Connect(os.Getenv("POSTGRES_URL"))
	if err != nil {
		logger.Error("failed to connect to database", slog.String("error", err.Error()))
		return
	}
	defer db.Close()

	logger.Info("successfully connected to database")

	err = startMigrations(db, logger)
	if err != nil {
		logger.Error("failed to start migrations", slog.String("error", err.Error()))
	}

	URLRepository := postgres.NewURLRepo(db)

	URLService := domain.NewURLService(URLRepository)
	setupServer(logger, cfg, URLService)

}

func setupLogger(env string) *slog.Logger {
	var logger *slog.Logger

	switch env {
	case "local":
		logger = slog.New(
			slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
				Level: slog.LevelDebug,
			}),
		)
	case "prod", "dev":
		logger = slog.New(
			slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
				Level: slog.LevelInfo,
			}),
		)
	default:
		logger = slog.New(
			slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
				Level: slog.LevelDebug,
			}),
		)
	}

	return logger
}

func startMigrations(db *sql.DB, logger *slog.Logger) error {
	if err := goose.SetDialect("postgres"); err != nil {
		logger.Error("failed to set postgres dialect", slog.String("error", err.Error()))
		return err
	}

	goose.SetLogger(slog.NewLogLogger(logger.Handler(), slog.LevelInfo))

	if err := goose.Up(db, "migrations"); err != nil {
		logger.Error("failed to up goose", slog.String("error", err.Error()))
		return err
	}

	return nil
}

func setupServer(logger *slog.Logger, cfg *config.Config, urlService *domain.URLService) {
	router := chi.NewRouter()
	router.Use(middleware.RequestID)
	router.Use(mvlogger.New(logger))
	router.Use(middleware.Recoverer)
	router.Use(middleware.URLFormat)

	router.Post("/api/v1/create-mapping", handlers.NewHandler(urlService, logger).SaveUrl)
	router.Get("/api/v1/alias/{alias}", handlers.NewHandler(urlService, logger).Redirect)
	srv := &http.Server{
		Addr:    cfg.Address,
		Handler: router,
		//timeout
	}

	if err := srv.ListenAndServe(); err != nil {
		logger.Error("server error", log.String("error", err.Error()))
	}

	logger.Info("server started")
}
