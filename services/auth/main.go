package main

import (
	"context"
	"errors"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mbrysin/PingTower/services/auth/handler"
	"github.com/mbrysin/PingTower/services/auth/repo"
	"github.com/mbrysin/PingTower/services/auth/service"
	"github.com/mbrysin/PingTower/services/auth/token"
)

func requiredEnv(name string) string {
	value := os.Getenv(name)
	if value == "" {
		log.Fatalf("%s is required", name)
	}
	return value
}

func main() {
	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	db, err := pgxpool.New(ctx, requiredEnv("DATABASE_URL"))
	if err != nil {
		log.Fatalf("create database pool: %v", err)
	}
	defer db.Close()

	if err := db.Ping(ctx); err != nil {
		log.Fatalf("ping database: %v", err)
	}

	tokens, err := token.NewManager(
		requiredEnv("JWT_SECRET"),
		"pingtower-auth",
		"pingtower-gateway",
	)
	if err != nil {
		log.Fatalf("create token manager: %v", err)
	}

	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	userRepo := repo.NewUsers(db, logger)
	authService := service.NewAuthService(userRepo)
	refreshRepo := repo.NewRefreshTokens(db, logger)
	refreshService := service.NewRefreshService(refreshRepo)

	secureCookieValue := os.Getenv("AUTH_COOKIE_SECURE")
	if secureCookieValue == "" {
		secureCookieValue = "false" // локальная разработка без HTTPS
	}

	secureCookie, err := strconv.ParseBool(secureCookieValue)
	if err != nil {
		log.Fatalf("AUTH_COOKIE_SECURE must be true or false: %v", err)
	}

	authHandler := handler.New(
		authService,
		tokens,
		refreshService,
		handler.Config{
			RefreshCookieSecure: secureCookie,
		},
	)

	router := gin.New()
	router.Use(gin.Logger(), gin.Recovery())
	authHandler.RegisterRoutes(router)

	addr := os.Getenv("AUTH_ADDR")
	if addr == "" {
		addr = ":8080"
	}

	server := &http.Server{
		Addr:              addr,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
	}

	serverErr := make(chan error, 1)
	go func() {
		logger.Info("auth service listening", "addr", addr)
		serverErr <- server.ListenAndServe()
	}()

	select {
	case err := <-serverErr:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("start auth server: %v", err)
		}
	case <-ctx.Done():
		logger.Info("shutting down auth service")

		shutdownCtx, cancel := context.WithTimeout(
			context.Background(),
			10*time.Second,
		)
		defer cancel()

		if err := server.Shutdown(shutdownCtx); err != nil {
			log.Printf("shutdown auth server: %v", err)
		}
	}
}
