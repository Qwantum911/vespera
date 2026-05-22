package main

import (
	"log"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
	httpSwagger "github.com/swaggo/http-swagger"

	"github.com/Qwantum911/masterme/config"
	_ "github.com/Qwantum911/masterme/docs"
	"github.com/Qwantum911/masterme/internal/handler"
	authmiddleware "github.com/Qwantum911/masterme/internal/middleware"
	"github.com/Qwantum911/masterme/internal/repository"
	"github.com/Qwantum911/masterme/internal/service"
)

// @title MasterMe API
// @version 1.0
// @description API for MasterMe MVP: auth, master profiles, and search.
// @host localhost:8080
// @BasePath /api/v1
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Type "Bearer " followed by a JWT token.
func main() {
	cfg := config.Load()

	if cfg.DBDSN == "" {
		log.Fatal("DB_DSN is required")
	}

	if cfg.JWTSecret == "" {
		log.Fatal("JWT_SECRET is required")
	}

	db, err := sqlx.Connect("postgres", cfg.DBDSN)
	if err != nil {
		log.Fatalf("connect to database: %v", err)
	}
	defer db.Close()

	userRepo := repository.NewUserRepository(db)
	authService := service.NewAuthService(userRepo, cfg.JWTSecret)
	authHandler := handler.NewAuthHandler(authService)
	profileService := service.NewProfileService(userRepo)
	profileHandler := handler.NewProfileHandler(profileService)
	listingRepo := repository.NewListingRepository(db)
	listingService := service.NewListingService(listingRepo)
	listingHandler := handler.NewListingHandler(listingService)
	notifRepo := repository.NewNotificationRepository(db)
	notifHandler := handler.NewNotificationHandler(notifRepo)
	bookingRepo := repository.NewBookingRepository(db)
	bookingSvc := service.NewBookingService(bookingRepo, listingRepo, notifRepo)
	bookingHandler := handler.NewBookingHandler(bookingSvc)
	messageRepo := repository.NewMessageRepository(db)
	messageSvc := service.NewMessageService(messageRepo, listingRepo)
	messageHandler := handler.NewMessageHandler(messageSvc)

	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	r.Use(cors.Handler(cors.Options{
		AllowedOrigins: cfg.CORSOrigins,
		AllowedMethods: []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders: []string{"Accept", "Authorization", "Content-Type"},
		MaxAge:         300,
	}))

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	r.Get("/ping", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("pong"))
	})

	r.Route("/api/v1", func(r chi.Router) {
		authHandler.RegisterRoutes(r)

		r.Group(func(r chi.Router) {
			r.Use(authmiddleware.Auth(cfg.JWTSecret))
			profileHandler.RegisterRoutes(r)
			listingHandler.RegisterRoutes(r)
			bookingHandler.RegisterRoutes(r)
			messageHandler.RegisterRoutes(r)
			notifHandler.RegisterRoutes(r)
		})
	})

	r.Get("/swagger/*", httpSwagger.WrapHandler)

	server := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           r,
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Printf("server started on :%s", cfg.Port)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("listen and serve: %v", err)
	}
}