package app

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"rainanDeveloper/golang-templ-htmx-crm/internal/auth"
	"rainanDeveloper/golang-templ-htmx-crm/internal/config"
	"rainanDeveloper/golang-templ-htmx-crm/internal/database"
	"rainanDeveloper/golang-templ-htmx-crm/internal/router"
	"rainanDeveloper/golang-templ-htmx-crm/internal/user"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

type App struct {
	Router *gin.Engine
	cfg    *config.Config
}

func New(cfg *config.Config) *App {
	// Validate config
	if err := validator.New().Struct(cfg); err != nil {
		log.Fatalf("failed to validate config: %v", err)
	}

	db, err := database.NewDatabase(cfg)
	if err != nil {
		log.Fatalf("failed to create database: %v", err)
	}

	userRepository := user.NewUserRepository(db)
	userService := user.NewUserService(userRepository)
	authService := auth.NewAuthService(userService, cfg)
	authHandler := auth.NewAuthHandler(authService)

	r := router.NewRouter()

	authHandler.RegisterRoutes(r) // Register auth routes

	r.Static("/public", "./web/static")                      // Serve public files
	r.StaticFile("/favicon.ico", "./web/static/favicon.ico") // Serve favicon.ico

	return &App{
		Router: r,
		cfg:    cfg,
	}
}

func (a *App) Run() {
	log.Printf("Starting application...")

	srv := &http.Server{
		Addr:    fmt.Sprintf(":%s", a.cfg.Port),
		Handler: a.Router,
	}

	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("failed to start server: %v", err)
		}
	}()
	// Log server started
	log.Printf("Server started on port %s", a.cfg.Port)

	// Signal handling
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	<-quit // Wait for signal to quit
	log.Printf("Received signal to quit, shutting down...")

	a.gracefulShutdown(srv)
}

func (a *App) gracefulShutdown(srv *http.Server) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("failed to shutdown server: %v", err)
	}

	log.Printf("Server shutdown gracefully")
}
