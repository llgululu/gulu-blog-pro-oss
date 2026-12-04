package main

import (
	"context"
	"io"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/joho/godotenv"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"

	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/config"
	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/pkg/database"
	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/pkg/logbuf"
	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/pkg/stats"
	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/repository"
	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/router"
)

func main() {
	// Load .env file. Try project root first ( ../.env ), then cwd.
	// Ignore error if the file does not exist (e.g. in Docker where env is injected).
	_ = godotenv.Load("../.env")
	if os.Getenv("JWT_SECRET") == "" {
		_ = godotenv.Load()
	}

	// Configure zerolog for human-readable console output during development.
	// A copy of every log line also feeds the in-memory ring buffer that backs
	// the admin "system logs" page.
	zerolog.TimeFieldFormat = zerolog.TimeFormatUnix
	log.Logger = zerolog.New(io.MultiWriter(
		zerolog.ConsoleWriter{Out: os.Stderr},
		logbuf.Default,
	)).With().Timestamp().Logger()

	// Load application configuration from environment variables.
	cfg, err := config.Load()
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to load configuration")
	}

	log.Info().
		Str("port", cfg.ServerPort).
		Str("mode", cfg.GinMode).
		Msg("Configuration loaded")

	// Connect to MongoDB.
	ctx := context.Background()
	if err := database.Connect(ctx, cfg.MongoURI, cfg.MongoDBName); err != nil {
		log.Fatal().Err(err).Msg("Failed to connect to MongoDB")
	}
	defer func() {
		if err := database.Disconnect(ctx); err != nil {
			log.Error().Err(err).Msg("Failed to disconnect from MongoDB")
		}
	}()
	log.Info().Str("database", cfg.MongoDBName).Msg("Connected to MongoDB")

	// Connect to Redis.
	if err := database.ConnectRedis(ctx, cfg.RedisAddr, cfg.RedisPassword, cfg.RedisDB); err != nil {
		log.Fatal().Err(err).Msg("Failed to connect to Redis")
	}
	defer func() {
		if err := database.CloseRedis(); err != nil {
			log.Error().Err(err).Msg("Failed to close Redis connection")
		}
	}()
	log.Info().Str("addr", cfg.RedisAddr).Msg("Connected to Redis")

	// Create database indexes.
	db := database.GetDB()
	if err := database.CreateIndexes(ctx, db); err != nil {
		log.Fatal().Err(err).Msg("Failed to create database indexes")
	}
	log.Info().Msg("Database indexes created")

	// Seed admin user on first run.
	if err := database.SeedAdminUser(ctx, db, cfg.AdminUsername, cfg.AdminPassword); err != nil {
		log.Fatal().Err(err).Msg("Failed to seed admin user")
	}

	// Initialize navigation and add the column entry when upgrading existing sites.
	if err := database.SeedNavMenus(ctx, db); err != nil {
		log.Fatal().Err(err).Msg("Failed to seed nav menus")
	}

	// Set up the HTTP server with all routes and middleware.
	engine := router.SetupRouter(cfg, db, database.GetRedisClient())

	// Start stats workers to consume access logs / pageview beacons.
	statsCtx, statsCancel := context.WithCancel(context.Background())
	stats.StartWorker(statsCtx, db)
	stats.StartPageviewWorker(statsCtx, db)
	stats.StartCron(statsCtx, db)
	configRepo := repository.NewSiteConfigRepository(db)
	stats.StartScheduledPublisher(statsCtx, db, configRepo)

	startHTTP(cfg, engine, statsCancel)
}

// startHTTP runs a single-port HTTP server (original behaviour).
func startHTTP(cfg *config.Config, handler http.Handler, statsCancel context.CancelFunc) {
	srv := &http.Server{
		Addr:              net.JoinHostPort(cfg.ServerHost, cfg.ServerPort),
		Handler:           handler,
		ReadHeaderTimeout: 15 * time.Second,
		ReadTimeout:       120 * time.Second, // allow bounded video uploads
		WriteTimeout:      360 * time.Second, // allow backup streams and AI requests with a 300s generation deadline
		IdleTimeout:       120 * time.Second,
	}

	go func() {
		log.Info().Str("addr", srv.Addr).Msg("Starting HTTP server")
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal().Err(err).Msg("Server failed to start")
		}
	}()

	waitShutdown(statsCancel, srv)
}

// waitShutdown listens for OS interrupt/terminate signals and performs graceful
// shutdown of the provided servers.
func waitShutdown(statsCancel context.CancelFunc, servers ...*http.Server) {
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	sig := <-quit
	log.Info().Str("signal", sig.String()).Msg("Shutdown signal received")

	// Stop stats worker and cron first.
	statsCancel()

	// Give outstanding requests 30 seconds to complete.
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	for _, srv := range servers {
		if err := srv.Shutdown(shutdownCtx); err != nil {
			log.Error().Err(err).Msg("Server forced to shutdown")
		}
	}

	log.Info().Msg("Server exited gracefully")
}
