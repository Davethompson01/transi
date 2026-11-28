package main

import (
	"context"
	"database/sql"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"transi/internals/handler"
	"transi/internals/middleware"
	"transi/internals/repositary"
	"transi/internals/route"
	"transi/internals/rss"
	auth "transi/internals/telegram"

	"github.com/go-chi/chi"
	_ "github.com/jackc/pgx/v5/stdlib"
)

func main() {
	// 1. Application lifecycle context.
	appCtx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	// 2. Connect to PostgreSQL.
	db, err := sql.Open("pgx", os.Getenv("DB_URL"))
	if err != nil {
		log.Fatal("Database initialization failed:", err)
	}
	defer db.Close()

	if err := db.PingContext(appCtx); err != nil {
		log.Fatal("Database connection failed:", err)
	}

	// initialize rss ingestion
	// 1. RSS Fetcher
	rssFetcher := rss.NewFetcher()

	// 2. PostgreSQL Repository
	rssRepository := repositary.NewRSSRepository(db)

	// 3. RabbitMQ Publisher
	rabbitMQPublisher := rabbitmq.NewPublisher(rabbitChannel)

	// 4. RSS Service
	rssService := rss.NewService(
		rssFetcher,
		rssRepository,
		rabbitMQPublisher,
	)

	// Run RSS ingestion in background.
	go func() {
		if err := rssService.Run(appCtx); err != nil {
			log.Printf("RSS service stopped: %v", err)
		}
	}()
	// 3. Initialize Telegram session encryption.
	sessionCipher, err := auth.NewSessionCipher(
		os.Getenv("TELEGRAM_SESSION_ENCRYPTION_KEY"),
	)
	if err != nil {
		log.Fatal("Session cipher initialization failed:", err)
	}

	// 4. Load Telegram application credentials.
	appID, err := strconv.Atoi(os.Getenv("TELEGRAM_APP_ID"))
	if err != nil || appID <= 0 {
		log.Fatal("Invalid TELEGRAM_APP_ID")
	}

	appHash := os.Getenv("TELEGRAM_APP_HASH")
	if appHash == "" {
		log.Fatal("TELEGRAM_APP_HASH is required")
	}

	// 5. Create ONE shared Telegram manager.
	manager := auth.NewManager(db, sessionCipher)

	// Initialize Telegram handler.
	telegramHandler := &handler.TelegramHandler{
		Manager:    manager,
		AppContext: appCtx,
		AppID:      appID,
		AppHash:    appHash,
	}

	// Initialize Chi router.
	router := chi.NewRouter()

	router.Route("/v1", func(r chi.Router) {
		r.Group(func(r chi.Router) {
			r.Use(middleware.APIKey)

			// Register Telegram routes.
			route.Telegram(r, telegramHandler)
		})
	})

	// 8. Start HTTP server.
	server := &http.Server{
		Addr:    ":8080",
		Handler: router,
	}

	serverErr := make(chan error, 1)

	go func() {
		log.Println("SIGNAL API running on :8080")

		err := server.ListenAndServe()
		if err != nil && err != http.ErrServerClosed {
			serverErr <- err
		}
	}()

	// 9. Wait for shutdown signal or server failure.
	select {
	case <-appCtx.Done():
		log.Println("Shutdown signal received")

	case err := <-serverErr:
		log.Printf("HTTP server failed: %v", err)
		stop()
	}

	// 10. Graceful shutdown.
	shutdownCtx, cancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Printf("HTTP shutdown error: %v", err)
	}

	manager.StopAll()

	log.Println("SIGNAL backend stopped")
}
