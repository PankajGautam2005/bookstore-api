package main

import (
	"errors"
	"io/fs"
	"log"
	"log/slog"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"

	"bookstore-api/internal/config"
	"bookstore-api/internal/handler"
	"bookstore-api/internal/repository"
	"bookstore-api/internal/service"
)

func main() {
	// Development convenience: load .env if present. Variables already set in
	// the real environment win, so production needs no .env file.
	if err := godotenv.Load(); err != nil && !errors.Is(err, fs.ErrNotExist) {
		log.Fatalf("read .env: %v", err)
	}

	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err) // fail fast with a clear message
	}
	setupLogging(cfg.LogLevel)

	db, err := repository.Connect(cfg.DatabaseURL)
	if err != nil {
		log.Fatal(err)
	}
	if err := repository.AutoMigrate(db); err != nil {
		log.Fatal(err)
	}

	// Wiring: repository -> service -> handler. No package-level state.
	bookHandler := handler.NewBookHandler(service.NewBookService(repository.NewGormBookRepository(db)))
	authorHandler := handler.NewAuthorHandler(service.NewAuthorService(repository.NewGormAuthorRepository(db)))

	r := gin.Default()
	bookHandler.RegisterRoutes(r)
	authorHandler.RegisterRoutes(r)

	slog.Info("starting server", "port", cfg.Port)
	if err := r.Run(":" + cfg.Port); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}

// setupLogging applies LOG_LEVEL to slog and puts Gin in release mode unless
// debugging. The level was already validated by config.Load.
func setupLogging(level string) {
	var l slog.Level
	_ = l.UnmarshalText([]byte(level))
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: l})))
	if level != "debug" {
		gin.SetMode(gin.ReleaseMode)
	}
}
