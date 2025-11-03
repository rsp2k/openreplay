package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"openreplay/backend/pkg/members"
	"openreplay/backend/pkg/members/api"
	"openreplay/backend/pkg/members/email"
	"openreplay/backend/pkg/members/service"

	"github.com/gorilla/mux"
	"github.com/jackc/pgx/v4/pgxpool"
)

func main() {
	fmt.Println("🚀 Starting OpenReplay Members API Test Server")
	fmt.Println("================================================")

	// Database configuration
	dbHost := getEnv("POSTGRES_HOST", "localhost")
	dbPort := getEnv("POSTGRES_PORT", "5432")
	dbUser := getEnv("POSTGRES_USER", "postgres")
	dbPassword := getEnv("POSTGRES_PASSWORD", "")
	dbName := getEnv("POSTGRES_DB", "openreplay")

	dbURL := fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable",
		dbUser, dbPassword, dbHost, dbPort, dbName)

	fmt.Printf("📊 Connecting to database: %s@%s:%s/%s\n", dbUser, dbHost, dbPort, dbName)

	// Initialize database pool
	poolConfig, err := pgxpool.ParseConfig(dbURL)
	if err != nil {
		log.Fatalf("❌ Unable to parse database URL: %v\n", err)
	}

	// Set connection pool settings
	poolConfig.MaxConns = 25
	poolConfig.MinConns = 5
	poolConfig.MaxConnLifetime = time.Hour
	poolConfig.MaxConnIdleTime = time.Minute * 30

	pool, err := pgxpool.ConnectConfig(context.Background(), poolConfig)
	if err != nil {
		log.Fatalf("❌ Unable to connect to database: %v\n", err)
	}
	defer pool.Close()

	// Test database connection
	if err := pool.Ping(context.Background()); err != nil {
		log.Fatalf("❌ Unable to ping database: %v\n", err)
	}
	fmt.Println("✅ Database connection established")

	// Initialize email configuration
	emailConfig := &email.Config{
		SMTPHost:     getEnv("EMAIL_SMTP_HOST", "smtp.example.com"),
		SMTPPort:     587,
		SMTPUsername: getEnv("EMAIL_SMTP_USERNAME", "noreply@openreplay.com"),
		SMTPPassword: getEnv("EMAIL_SMTP_PASSWORD", ""),
		FromAddress:  getEnv("EMAIL_FROM_ADDRESS", "noreply@openreplay.com"),
		FromName:     getEnv("EMAIL_FROM_NAME", "OpenReplay"),
		Enabled:      getEnv("EMAIL_ENABLED", "false") == "true",
	}

	if emailConfig.Enabled {
		fmt.Println("📧 Email sending: ENABLED")
	} else {
		fmt.Println("📧 Email sending: DISABLED (emails will be logged)")
	}

	// Initialize service configuration
	serviceConfig := &service.Config{
		InvitationExpiryDays: 7,
		InvitationBaseURL:    getEnv("INVITATION_BASE_URL", "http://localhost:3000"),
		MaxInvitationsPerDay: 100,
		TokenLength:          43,
	}

	fmt.Println("⚙️  Service configuration loaded")

	// Initialize members service
	membersHandlers := members.InitializeMembersService(pool, emailConfig, serviceConfig)
	fmt.Println("✅ Members API initialized")

	// Create router
	router := mux.NewRouter()

	// Register members API routes with test auth middleware
	fmt.Println("📝 Registering API endpoints (with test auth):")
	apiPrefix := "/api"

	for _, desc := range membersHandlers.GetAll() {
		// Wrap each handler with the API's built-in test auth middleware
		// This creates a test user (admin@openreplay.com, role: admin)
		authedHandler := api.AuthMiddleware(http.HandlerFunc(desc.Handler))
		router.Handle(apiPrefix+desc.Path, authedHandler).Methods(desc.Method)
		fmt.Printf("   %-6s %s%s\n", desc.Method, apiPrefix, desc.Path)
	}

	// Add health check endpoint
	router.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"healthy","service":"members-api"}`))
	}).Methods("GET")
	fmt.Println("   GET    /health")

	// Add CORS middleware for development
	router.Use(corsMiddleware)

	// Add request logging middleware
	router.Use(loggingMiddleware)

	// Start HTTP server
	port := getEnv("PORT", "8080")
	addr := fmt.Sprintf(":%s", port)

	server := &http.Server{
		Addr:         addr,
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Start server in goroutine
	go func() {
		fmt.Println("================================================")
		fmt.Printf("🎯 Server listening on http://localhost%s\n", addr)
		fmt.Println("================================================")
		fmt.Println("Press Ctrl+C to stop")
		fmt.Println()

		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("❌ Server failed to start: %v\n", err)
		}
	}()

	// Wait for interrupt signal to gracefully shutdown the server
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	fmt.Println("\n🛑 Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Fatalf("❌ Server forced to shutdown: %v\n", err)
	}

	fmt.Println("✅ Server stopped gracefully")
}

// getEnv gets an environment variable with a default value
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// corsMiddleware adds CORS headers for development
func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		w.Header().Set("Access-Control-Max-Age", "3600")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}

// loggingMiddleware logs HTTP requests
func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		// Create a response writer wrapper to capture status code
		wrapped := &responseWriter{ResponseWriter: w, statusCode: http.StatusOK}

		next.ServeHTTP(wrapped, r)

		duration := time.Since(start)
		fmt.Printf("%s %s %d %v\n",
			r.Method,
			r.RequestURI,
			wrapped.statusCode,
			duration,
		)
	})
}

// responseWriter wraps http.ResponseWriter to capture status code
type responseWriter struct {
	http.ResponseWriter
	statusCode int
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}
